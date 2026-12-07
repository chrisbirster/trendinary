// Package socialattention discovers bounded attention patterns from
// genuine social observations without downloading media or inventing signals.
package socialattention

import (
	"net"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxTextBytes  = 2048
	MaxHashtags   = 8
	MaxLinks      = 4
	MaxPhrases    = 8
	MaxKeyBytes   = 192
	MaxTokenBytes = 48
	MaxTokens     = 64
	MaxLinkBytes  = 512
)

type Kind string

const (
	KindHashtag Kind = "hashtag"
	KindPhrase  Kind = "phrase"
	KindLink    Kind = "link"
)

// Key represents a possible topic, not a confirmed trend.
type Key struct {
	Kind  Kind
	Value string
}

func (k Key) String() string {
	return string(k.Kind) + ":" + k.Value
}

type Extraction struct {
	Hashtags []string
	Phrases  []string
	Links    []string
}

func (e Extraction) Keys() []Key {
	out := make(
		[]Key,
		0,
		len(e.Hashtags)+len(e.Phrases)+len(e.Links),
	)

	for _, value := range e.Hashtags {
		out = append(out, Key{
			Kind:  KindHashtag,
			Value: value,
		})
	}

	for _, value := range e.Phrases {
		out = append(out, Key{
			Kind:  KindPhrase,
			Value: value,
		})
	}

	for _, value := range e.Links {
		out = append(out, Key{
			Kind:  KindLink,
			Value: value,
		})
	}

	return out
}

var ignoredWords = map[string]struct{}{
	"a": {}, "an": {}, "and": {}, "are": {},
	"as": {}, "at": {}, "be": {}, "but": {},
	"by": {}, "can": {}, "for": {}, "from": {},
	"had": {}, "has": {}, "have": {}, "he": {},
	"her": {}, "here": {}, "him": {}, "his": {},
	"how": {}, "i": {}, "if": {}, "in": {},
	"is": {}, "it": {}, "its": {}, "just": {},
	"me": {}, "more": {}, "my": {}, "new": {},
	"not": {}, "of": {}, "on": {}, "one": {},
	"or": {}, "our": {}, "out": {}, "really": {},
	"she": {}, "so": {}, "some": {}, "that": {},
	"the": {}, "their": {}, "them": {}, "then": {},
	"there": {}, "these": {}, "they": {}, "this": {},
	"those": {}, "to": {}, "too": {}, "up": {},
	"us": {}, "very": {}, "was": {}, "we": {},
	"were": {}, "what": {}, "when": {}, "where": {},
	"who": {}, "why": {}, "will": {}, "with": {},
	"would": {}, "you": {}, "your": {},
	"lol": {}, "lmao": {}, "omg": {},
	"please": {}, "thanks": {}, "today": {},
	"everyone": {}, "people": {}, "thing": {},
	"things": {}, "going": {}, "like": {},
}

var ignoredHashtags = map[string]struct{}{
	"fyp":        {},
	"foryou":     {},
	"foryoupage": {},
	"viral":      {},
	"trending":   {},
	"follow":     {},
	"followme":   {},
	"like":       {},
	"repost":     {},
	"ad":         {},
	"sponsored":  {},
}

func boundedText(value string) string {
	if len(value) > MaxTextBytes {
		value = value[:MaxTextBytes]
	}

	return strings.ToValidUTF8(value, "")
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) ||
		unicode.IsNumber(r) || unicode.IsMark(r)
}

func isHashtagRune(r rune) bool {
	return isWordRune(r) || r == '_'
}

func meaningfulWord(value string) bool {
	if utf8.RuneCountInString(value) < 3 {
		return false
	}

	if _, ignored := ignoredWords[value]; ignored {
		return false
	}

	hasLetter := false

	for _, r := range value {
		if unicode.IsLetter(r) {
			hasLetter = true
			break
		}
	}

	return hasLetter
}

func appendUnique(
	values []string,
	value string,
	limit int,
) []string {
	if value == "" ||
		len(value) > MaxKeyBytes ||
		len(values) >= limit {
		return values
	}

	for _, existing := range values {
		if existing == value {
			return values
		}
	}

	return append(
		values,
		strings.Clone(value),
	)
}

// Extract reads at most MaxTextBytes and returns a small bounded
// set of candidate topic keys. It performs no network requests.
func Extract(text string) Extraction {
	text = boundedText(text)

	result := Extraction{}

	withoutLinks, links := extractLinks(text)

	result.Hashtags = extractHashtags(withoutLinks)

	result.Links = links

	result.Phrases = culturalPhrases(withoutLinks)

	return result
}

func extractHashtags(text string) []string {
	out := make([]string, 0, MaxHashtags)

	for index := 0; index < len(text); {
		r, size := utf8.DecodeRuneInString(
			text[index:],
		)

		if r != '#' {
			index += size
			continue
		}

		// Do not treat a fragment inside a word as a hashtag.
		if index > 0 {
			previous, _ := utf8.DecodeLastRuneInString(
				text[:index],
			)

			if isWordRune(previous) {
				index += size
				continue
			}
		}

		start := index + size
		end := start

		for end < len(text) {
			value, width := utf8.DecodeRuneInString(
				text[end:],
			)

			if !isHashtagRune(value) {
				break
			}

			end += width
		}

		index = end

		if end == start {
			continue
		}

		if end-start > MaxTokenBytes {
			continue
		}

		tag := strings.ToLower(
			text[start:end],
		)

		if !meaningfulWord(tag) {
			continue
		}

		if _, ignored := ignoredHashtags[tag]; ignored {
			continue
		}

		out = appendUnique(
			out,
			tag,
			MaxHashtags,
		)

		if len(out) == MaxHashtags {
			break
		}
	}

	return out
}

func extractLinks(text string) (string, []string) {
	out := make([]string, 0, MaxLinks)

	var cleaned strings.Builder

	cleaned.Grow(len(text))

	for _, field := range strings.Fields(text) {
		value := strings.Trim(
			field,
			"()[]{}<>\"'.,!?;:",
		)

		lower := strings.ToLower(value)

		if strings.HasPrefix(lower, "https://") ||
			strings.HasPrefix(lower, "http://") {

			if canonical := canonicalLink(value); canonical != "" {
				out = appendUnique(
					out,
					canonical,
					MaxLinks,
				)
			}

			// Remove URLs from phrase extraction. Hostnames
			// and tracking parameters are not semantic topics.
			cleaned.WriteString(" . ")

			continue
		}

		if cleaned.Len() > 0 {
			cleaned.WriteByte(' ')
		}

		cleaned.WriteString(field)
	}

	return cleaned.String(), out
}

// canonicalLink normalizes public-looking web references without resolving
// DNS or fetching their contents.
//
// This is a discovery key, not an SSRF-safe fetch authorization decision.
// No consumer may use this result as permission to make a network request.
func canonicalLink(value string) string {
	if len(value) > MaxLinkBytes {
		return ""
	}

	parsed, err := url.Parse(value)

	if err != nil ||
		parsed.User != nil ||
		parsed.Host == "" ||
		parsed.Opaque != "" {
		return ""
	}

	if parsed.Scheme != "https" &&
		parsed.Scheme != "http" {
		return ""
	}

	host := strings.ToLower(
		parsed.Hostname(),
	)

	host = strings.TrimSuffix(host, ".")
	host = strings.TrimPrefix(host, "www.")

	if host == "" ||
		host == "localhost" ||
		strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") ||
		!strings.Contains(host, ".") {
		return ""
	}

	// Do not retain numeric host references as public media keys.
	if net.ParseIP(host) != nil {
		return ""
	}

	port := parsed.Port()

	if port != "" &&
		port != "80" &&
		port != "443" {
		return ""
	}

	path := strings.TrimRight(
		parsed.EscapedPath(),
		"/",
	)

	if path == "" {
		// A generic homepage is not a specific cultural topic.
		return ""
	}

	// Preserve the identity of YouTube videos while ignoring
	// tracking and playlist context.
	if host == "youtube.com" &&
		path == "/watch" {

		id := parsed.Query().Get("v")

		if id == "" ||
			len(id) > 32 {
			return ""
		}

		for _, r := range id {
			if !unicode.IsLetter(r) &&
				!unicode.IsNumber(r) &&
				r != '-' &&
				r != '_' {
				return ""
			}
		}

		path = "/watch?v=" + id

	} else if host == "youtu.be" {
		id := strings.TrimPrefix(path, "/")

		if id == "" ||
			len(id) > 32 ||
			strings.Contains(id, "/") {
			return ""
		}

		for _, r := range id {
			if !unicode.IsLetter(r) &&
				!unicode.IsNumber(r) &&
				r != '-' &&
				r != '_' {
				return ""
			}
		}

		host = "youtube.com"
		path = "/watch?v=" + id
	}

	// Other query strings may contain tracking data, credentials
	// or private values. Do not retain them in the attention index.
	//
	// This can collapse query-based resources; such keys are only
	// discovery hints and never proof of independent corroboration.
	key := host + path

	if len(key) > MaxKeyBytes {
		return ""
	}

	return key
}

func tokenize(text string) []string {
	words := make([]string, 0, MaxTokens)

	var token strings.Builder

	flush := func() {
		if token.Len() == 0 {
			return
		}

		word := token.String()

		if len(word) <= MaxTokenBytes &&
			len(words) < MaxTokens {
			words = append(
				words,
				strings.Clone(word),
			)
		}

		token.Reset()
	}

	for _, r := range text {
		if isWordRune(r) {
			if token.Len() <= MaxTokenBytes {
				token.WriteRune(
					unicode.ToLower(r),
				)
			}

			continue
		}

		flush()

		if len(words) == MaxTokens {
			break
		}
	}

	flush()

	return words
}

func extractPhrases(text string) []string {
	words := tokenize(text)

	out := make([]string, 0, MaxPhrases)

	// Prefer more distinctive three-word phrases, then four-word
	// phrases and finally two-word phrases.
	//
	// Interior stopwords are retained so "finding my Spotify"
	// can preserve its natural meaning rather than manufacturing
	// an unrelated sequence of words.
	for _, width := range []int{3, 4, 2} {
		for start := 0; start+width <= len(words); start++ {
			end := start + width

			if !meaningfulWord(words[start]) ||
				!meaningfulWord(words[end-1]) {
				continue
			}

			meaningful := 0

			for _, word := range words[start:end] {
				if meaningfulWord(word) {
					meaningful++
				}
			}

			if meaningful < 2 || !specificWords(words[start:end]) {
				continue
			}

			phrase := strings.Join(
				words[start:end],
				" ",
			)

			out = appendUnique(
				out,
				phrase,
				MaxPhrases,
			)

			if len(out) == MaxPhrases {
				return out
			}
		}
	}

	return out
}
