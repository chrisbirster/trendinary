package model

import (
	"strings"
	"unicode/utf8"
)

// CompactSignal bounds retained discovery data and detaches strings from
// potentially much larger decoder buffers. Never truncate identifiers or URLs.
func CompactSignal(v Signal) (Signal, bool) {
	if v.ID == "" || len(v.ID) > 1024 || len(v.URL) > 4096 ||
		len(v.Source.URL) > 4096 || len(v.Source.Domain) > 253 ||
		len(v.Source.Name) > 512 || len(v.Author) > 512 || len(v.AuthorID) > 512 ||
		len(v.DiscoveryChannel) > 128 || len(v.PublishedAt) > 128 {
		return Signal{}, false
	}
	// Identity fields must be valid UTF-8 without repair: repairing them
	// could merge distinct upstream identifiers.
	for _, value := range []string{v.ID, v.URL, v.Source.URL, v.AuthorID, v.DiscoveryChannel} {
		if !utf8.ValidString(value) {
			return Signal{}, false
		}
	}
	if strings.TrimSpace(v.ID) == "" || strings.TrimSpace(v.ID) != v.ID {
		return Signal{}, false
	}
	v.ID = strings.Clone(v.ID)
	v.URL = strings.Clone(v.URL)
	v.Source.URL = strings.Clone(v.Source.URL)
	v.Source.Domain = strings.Clone(v.Source.Domain)
	v.Source.Name = strings.Clone(v.Source.Name)
	v.Author = strings.Clone(v.Author)
	v.AuthorID = strings.Clone(v.AuthorID)
	v.DiscoveryChannel = strings.Clone(v.DiscoveryChannel)
	v.PublishedAt = strings.Clone(v.PublishedAt)
	v.Title = compactText(v.Title, 1024)
	v.Text = compactText(v.Text, 2048)
	v.ClusterText = compactText(v.ClusterText, 2048)
	if v.Actor != nil {
		a := *v.Actor
		if len(a.DID) > 512 || len(a.Handle) > 512 {
			v.Actor = nil
		} else {
			a.DID = strings.Clone(a.DID)
			a.Handle = strings.Clone(a.Handle)
			a.DisplayName = compactText(a.DisplayName, 512)
			if len(a.Avatar) > 4096 {
				a.Avatar = ""
			}
			a.Avatar = strings.Clone(a.Avatar)
			v.Actor = &a
		}
	}
	if v.Source.Bias != nil {
		b := *v.Source.Bias
		b.Label = BiasLabel(compactText(string(b.Label), 128))
		b.Provider = compactText(b.Provider, 512)
		b.Confidence = compactText(b.Confidence, 128)
		b.Scope = compactText(b.Scope, 512)
		b.AsOf = compactText(b.AsOf, 128)
		if len(b.MethodologyURL) > 4096 {
			b.MethodologyURL = ""
		}
		if len(b.RatingURL) > 4096 {
			b.RatingURL = ""
		}
		b.MethodologyURL = strings.Clone(b.MethodologyURL)
		b.RatingURL = strings.Clone(b.RatingURL)
		if b.Score != nil {
			score := *b.Score
			b.Score = &score
		}
		v.Source.Bias = &b
	}
	return v, true
}

func compactText(s string, limit int) string {
	if len(s) > limit {
		s = s[:limit]
	}
	return strings.Clone(strings.ToValidUTF8(s, ""))
}

// CompactSignals retains up to limit valid signals in source order.
func CompactSignals(values []Signal, limit int) []Signal {
	limit = max(0, min(len(values), limit))
	out := make([]Signal, 0, limit)
	for _, v := range values {
		if len(out) == limit {
			break
		}
		if compact, ok := CompactSignal(v); ok {
			out = append(out, compact)
		}
	}
	return out
}
