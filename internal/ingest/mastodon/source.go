// Package mastodon consumes explicitly approved public trend APIs.
// It never fetches linked pages, media or account timelines.
package mastodon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/chrisbirster/trendinary/internal/ingest/httpbudget"
	"github.com/chrisbirster/trendinary/internal/model"
	"golang.org/x/net/html"
)

const (
	MaxInstances     = 2
	MaxResults       = 10
	MaxResponseBytes = 2 << 20
	MaxRobotsBytes   = 64 << 10
	MaxTextBytes     = 2048
	RequestTimeout   = 5 * time.Second
	PollInterval     = 30 * time.Minute
	userAgent        = "Trendinary (+https://trendinary.com)"
)

var ErrRobotsDenied = errors.New(
	"instance robots policy does not permit collection",
)

type Kind string

const (
	Tags     Kind = "tags"
	Statuses Kind = "statuses"
	Links    Kind = "links"
)

type Source struct {
	client   *http.Client
	instance string
	kind     Kind

	mu       sync.Mutex
	requests int64
}

type historyEntry struct {
	Day      string `json:"day"`
	Uses     string `json:"uses"`
	Accounts string `json:"accounts"`
}

type trendEntry struct {
	Name        string          `json:"name"`
	URL         string          `json:"url"`
	URI         string          `json:"uri"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Content     string          `json:"content"`
	CreatedAt   string          `json:"created_at"`
	Visibility  string          `json:"visibility"`
	Language    string          `json:"language"`
	Sensitive   bool            `json:"sensitive"`
	SpoilerText string          `json:"spoiler_text"`
	History     []historyEntry  `json:"history"`
	Reblog      json.RawMessage `json:"reblog"`
	Account     struct {
		URL string `json:"url"`
	} `json:"account"`
}

// ApprovedInstances parses an operator-reviewed allowlist.
//
// Adding an instance to this list attests that the intended automated
// collection, retention and downstream use have been reviewed.
// Public availability alone is not permission.
func ApprovedInstances(raw string) ([]string, error) {
	var out []string
	seen := map[string]bool{}

	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)

		if part == "" {
			continue
		}

		instance, err := normalizeInstance(part)

		if err != nil {
			return nil, err
		}

		if seen[instance] {
			continue
		}

		if len(out) == MaxInstances {
			return nil, fmt.Errorf(
				"at most %d approved Mastodon instances",
				MaxInstances,
			)
		}

		seen[instance] = true
		out = append(out, instance)
	}

	return out, nil
}

func normalizeInstance(raw string) (string, error) {
	if len(raw) > 256 {
		return "", fmt.Errorf("instance URL too long")
	}

	u, err := url.Parse(raw)

	if err != nil ||
		u.Scheme != "https" ||
		u.Host == "" ||
		u.User != nil ||
		u.RawQuery != "" ||
		u.Fragment != "" ||
		(u.Path != "" && u.Path != "/") {
		return "", fmt.Errorf(
			"instance must be an HTTPS origin",
		)
	}

	host := strings.ToLower(u.Hostname())

	if net.ParseIP(host) != nil ||
		host == "localhost" ||
		strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") ||
		!strings.Contains(host, ".") ||
		u.Port() != "" {
		return "", fmt.Errorf(
			"instance must be a public DNS hostname",
		)
	}

	return "https://" + host, nil
}

func New(
	client *http.Client,
	instance string,
	kind Kind,
) (*Source, error) {
	origin, err := normalizeInstance(instance)

	if err != nil {
		return nil, err
	}

	switch kind {
	case Tags, Statuses, Links:
	default:
		return nil, fmt.Errorf(
			"unsupported Mastodon trend kind %q",
			kind,
		)
	}

	if client == nil {
		client = httpbudget.NewClient(RequestTimeout)
	}

	// Copy the client instead of altering a shared client's policy.
	bounded := *client
	bounded.Timeout = RequestTimeout
	bounded.CheckRedirect = func(
		_ *http.Request,
		_ []*http.Request,
	) error {
		return http.ErrUseLastResponse
	}

	return &Source{
		client:   &bounded,
		instance: origin,
		kind:     kind,
	}, nil
}

func (s *Source) Name() string {
	return "mastodon:" +
		strings.TrimPrefix(s.instance, "https://") +
		":" + string(s.kind)
}

func (s *Source) Endpoint() string {
	return s.instance +
		"/api/v1/trends/" +
		string(s.kind)
}

func (s *Source) RequestDiagnostics() (int64, int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.requests, 0
}

func (s *Source) request(
	ctx context.Context,
	endpoint string,
) (*http.Response, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)

	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", userAgent)
	req.Header.Set(
		"Accept",
		"application/json, text/plain",
	)

	s.mu.Lock()
	s.requests++
	s.mu.Unlock()

	return s.client.Do(req)
}

// robotsPermitted deliberately uses a conservative policy.
//
// If any applicable or ambiguous restriction could prohibit this
// API path, fail closed. This is not a full RFC 9309 implementation.
// In particular, it never overrides Disallow using an Allow rule.
//
// Operator approval and review remain mandatory.
func robotsPermitted(data string, path string) bool {
	applicable := false
	haveDirective := false

	for _, line := range strings.Split(data, "\n") {
		line, _, _ = strings.Cut(line, "#")
		key, value, ok := strings.Cut(line, ":")

		if !ok {
			continue
		}

		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)

		if key == "user-agent" {
			if haveDirective {
				applicable = false
				haveDirective = false
			}

			agent := strings.ToLower(value)

			if agent == "*" ||
				(agent != "" &&
					strings.Contains("trendinary", agent)) {
				applicable = true
			}

			continue
		}

		haveDirective = true

		if !applicable ||
			key != "disallow" ||
			value == "" {
			continue
		}

		// Complex patterns are conservatively denied rather
		// than guessed at or treated as unrestricted.
		if strings.ContainsAny(value, "*$%") {
			return false
		}

		if strings.HasPrefix(path, value) {
			return false
		}
	}

	return true
}

func (s *Source) checkRobots(
	ctx context.Context,
) error {
	res, err := s.request(
		ctx,
		s.instance+"/robots.txt",
	)

	if err != nil {
		return err
	}

	defer res.Body.Close()

	// A missing robots document is not itself a grant of permission.
	// The explicitly reviewed instance allowlist is still required.
	if res.StatusCode == http.StatusNotFound {
		return nil
	}

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf(
			"robots policy HTTP %d",
			res.StatusCode,
		)
	}

	data, err := httpbudget.ReadAll(
		res.Body,
		MaxRobotsBytes,
	)

	if err != nil {
		return err
	}

	if !robotsPermitted(
		string(data),
		"/api/v1/trends/"+string(s.kind),
	) {
		return ErrRobotsDenied
	}

	return nil
}

func publicReference(raw string) bool {
	if raw == "" || len(raw) > 1024 {
		return false
	}

	u, err := url.Parse(raw)

	if err != nil ||
		u.Scheme != "https" ||
		u.User != nil ||
		u.Hostname() == "" ||
		net.ParseIP(u.Hostname()) != nil {
		return false
	}

	host := strings.ToLower(u.Hostname())

	return strings.Contains(host, ".") &&
		!strings.HasSuffix(host, ".local") &&
		!strings.HasSuffix(host, ".localhost")
}

func identity(prefix, raw string) string {
	sum := sha256.Sum256([]byte(raw))

	return prefix + ":" +
		hex.EncodeToString(sum[:16])
}

func bounded(value string, limit int) string {
	if len(value) > limit {
		value = value[:limit]
	}

	return strings.Clone(
		strings.ToValidUTF8(value, ""),
	)
}

func plainText(raw string) string {
	if len(raw) > 16<<10 {
		return ""
	}

	tokenizer := html.NewTokenizer(
		strings.NewReader(raw),
	)

	var out strings.Builder

	skip := false

	for out.Len() < MaxTextBytes {
		switch tokenizer.Next() {
		case html.ErrorToken:
			return strings.TrimSpace(
				bounded(out.String(), MaxTextBytes),
			)

		case html.StartTagToken:
			name, _ := tokenizer.TagName()

			if string(name) == "script" ||
				string(name) == "style" {
				skip = true
			}

			out.WriteByte(' ')

		case html.EndTagToken:
			name, _ := tokenizer.TagName()

			if string(name) == "script" ||
				string(name) == "style" {
				skip = false
			}

			out.WriteByte(' ')

		case html.TextToken:
			if !skip {
				remaining :=
					MaxTextBytes - out.Len()

				text := tokenizer.Text()

				if len(text) > remaining {
					text = text[:remaining]
				}

				out.Write(text)
			}
		}
	}

	return strings.TrimSpace(
		bounded(out.String(), MaxTextBytes),
	)
}

func countString(value string) int64 {
	if len(value) > 18 {
		return 0
	}

	parsed, err := strconv.ParseInt(value, 10, 64)

	if err != nil || parsed < 0 {
		return 0
	}

	return parsed
}

func latestHistory(
	values []historyEntry,
) (string, int64, int64) {
	var latest int64
	var uses int64
	var accounts int64

	for _, value := range values {
		day := countString(value.Day)

		if day <= latest ||
			day > 4102444800 {
			continue
		}

		latest = day
		uses = countString(value.Uses)
		accounts = countString(value.Accounts)
	}

	if latest == 0 {
		return "", 0, 0
	}

	return time.Unix(latest, 0).
		UTC().Format(time.RFC3339), uses, accounts
}

func (s *Source) normalize(
	entry trendEntry,
) (model.Signal, bool) {
	// All three endpoints represent a single Mastodon
	// discovery platform. Separate instances and endpoints
	// must not manufacture independent platforms.
	source := model.Source{
		Name:   "Mastodon",
		Domain: "mastodon",
		URL:    s.instance,
	}

	signal := model.Signal{
		Source:           source,
		DiscoveryChannel: "mastodon",
	}

	switch s.kind {
	case Tags:
		name := strings.ToLower(
			strings.TrimSpace(entry.Name),
		)

		if name == "" ||
			len(name) > 96 ||
			!utf8.ValidString(name) ||
			!publicReference(entry.URL) {
			return model.Signal{}, false
		}

		day, uses, accounts :=
			latestHistory(entry.History)

		signal.ID = identity(
			"mastodon-tag",
			s.instance+"|"+name,
		)

		signal.Title = "#" + name
		signal.ClusterText = name
		signal.URL = entry.URL
		signal.PublishedAt = day

		signal.Text = fmt.Sprintf(
			"Instance-reported daily hashtag activity: "+
				"%d uses, %d accounts.",
			uses,
			accounts,
		)

	case Statuses:
		if entry.Visibility != "public" ||
			entry.Sensitive ||
			entry.SpoilerText != "" ||
			(len(entry.Reblog) != 0 &&
				string(entry.Reblog) != "null") {
			return model.Signal{}, false
		}

		// Canonical ActivityPub URI, not the instance-local ID,
		// is the identity shared by federated copies.
		if !publicReference(entry.URI) ||
			!publicReference(entry.URL) ||
			!publicReference(entry.Account.URL) {
			return model.Signal{}, false
		}

		text := plainText(entry.Content)

		if len(strings.Fields(text)) < 4 {
			return model.Signal{}, false
		}

		at, err := time.Parse(
			time.RFC3339Nano,
			entry.CreatedAt,
		)

		if err != nil {
			return model.Signal{}, false
		}

		signal.ID = identity(
			"mastodon-status",
			entry.URI,
		)

		signal.Text = text
		signal.ClusterText = text
		signal.URL = entry.URL
		signal.AuthorID = entry.Account.URL

		signal.PublishedAt =
			at.UTC().Format(time.RFC3339)

	case Links:
		if !publicReference(entry.URL) ||
			strings.TrimSpace(entry.Title) == "" {
			return model.Signal{}, false
		}

		link, err := url.Parse(entry.URL)

		if err != nil {
			return model.Signal{}, false
		}

		link.Fragment = ""

		signal.ID = identity(
			"mastodon-link",
			link.String(),
		)

		signal.Title = bounded(
			strings.TrimSpace(entry.Title),
			512,
		)

		signal.ClusterText = signal.Title
		signal.URL = link.String()

		day, uses, accounts :=
			latestHistory(entry.History)

		signal.PublishedAt = day

		signal.Text = fmt.Sprintf(
			"Instance-reported daily link activity: "+
				"%d uses, %d accounts.",
			uses,
			accounts,
		)

	default:
		return model.Signal{}, false
	}

	// Do not map instance counters into likes or engagement.
	// Their sampling and meaning differ from other platforms.
	return model.CompactSignal(signal)
}

func (s *Source) Discover(
	ctx context.Context,
) ([]model.Signal, error) {
	if err := s.checkRobots(ctx); err != nil {
		return nil, err
	}

	res, err := s.request(
		ctx,
		s.Endpoint()+"?limit=10",
	)

	if err != nil {
		return nil, err
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"Mastodon %s returned HTTP %d",
			s.kind,
			res.StatusCode,
		)
	}

	// Read at most 2 MiB plus one sentinel byte.
	// An oversized response is rejected in its entirety.
	data, err := httpbudget.ReadAll(
		res.Body,
		MaxResponseBytes,
	)

	if err != nil {
		return nil, err
	}

	decoder := json.NewDecoder(
		strings.NewReader(string(data)),
	)

	start, err := decoder.Token()

	if err != nil {
		return nil, err
	}

	if start != json.Delim('[') {
		return nil, fmt.Errorf(
			"expected Mastodon trend array",
		)
	}

	out := make([]model.Signal, 0, MaxResults)
	seen := map[string]bool{}
	count := 0

	for decoder.More() {
		if count == MaxResults {
			return nil, fmt.Errorf(
				"Mastodon exceeded requested result limit",
			)
		}

		count++

		var entry trendEntry

		if err := decoder.Decode(&entry); err != nil {
			return nil, err
		}

		value, ok := s.normalize(entry)

		if !ok || seen[value.ID] {
			continue
		}

		seen[value.ID] = true
		out = append(out, value)
	}

	if _, err := decoder.Token(); err != nil {
		return nil, err
	}

	var trailing json.RawMessage

	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf(
				"unexpected trailing JSON",
			)
		}

		return nil, err
	}

	return out, nil
}
