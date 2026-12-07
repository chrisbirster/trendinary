package scanner

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/chrisbirster/trendinary/internal/model"
)

// webEvidenceURL is a comparison key only. Never rewrite persisted URLs,
// follow redirects, infer canonical links or merge different schemes/hosts.
func webEvidenceURL(raw string) string {
	if len(raw) > 4096 || !utf8.ValidString(raw) || strings.TrimSpace(raw) != raw {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Opaque != "" || u.Hostname() == "" ||
		(u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	port := u.Port()
	if port != "" && !((u.Scheme == "https" && port == "443") || (u.Scheme == "http" && port == "80")) {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	// Preserve path escaping, slash, case and semantic query ordering.
	// Removing a known tracking parameter is deliberately narrower than
	// sorting or re-encoding arbitrary query parameters.
	if _, err := url.ParseQuery(u.RawQuery); err != nil {
		return ""
	}
	parts := strings.Split(u.RawQuery, "&")
	kept := make([]string, 0, len(parts))
	for _, part := range parts {
		name, _, _ := strings.Cut(part, "=")
		name, err = url.QueryUnescape(name)
		if err != nil {
			return ""
		}
		switch strings.ToLower(name) {
		case "utm_source", "utm_medium", "utm_campaign", "utm_term", "utm_content", "utm_id", "fbclid", "gclid":
			continue
		}
		kept = append(kept, part)
	}
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	key := u.Scheme + "://" + host + path
	if query := strings.Join(kept, "&"); query != "" {
		key += "?" + query
	}
	return key
}

func independentEvidenceKeys(signal model.Signal) []string {
	platform, _ := signalPlatform(signal)
	keys := make([]string, 0, 3)
	if signal.ID != "" && len(signal.ID) <= 1024 && utf8.ValidString(signal.ID) {
		// Source-native IDs are scoped by platform. Open-web adapters may
		// use different ID schemes, so URL comparison is a second key.
		scope := platform
		if platform == "web" {
			scope += ":" + strings.ToLower(strings.TrimSpace(signal.DiscoveryChannel))
			scope += ":" + strings.ToLower(strings.TrimSpace(signal.Source.Domain))
		}
		keys = append(keys, "id:"+scope+"\x00"+signal.ID)
	}
	if platform == "web" {
		if key := webEvidenceURL(signal.URL); key != "" {
			keys = append(keys, "url:"+key)
		}
	}
	if fingerprint := evidenceFingerprint(signal); fingerprint != "" {
		sum := sha256.Sum256([]byte(fingerprint))
		keys = append(keys, "content:"+hex.EncodeToString(sum[:]))
	}
	return keys
}
