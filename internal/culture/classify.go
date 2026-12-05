// Package culture classifies attention patterns without modifying
// trend popularity, confidence tiers or provenance.
package culture

import (
	"strings"
	"unicode"

	"github.com/chrisbirster/trendinary/internal/model"
)

type Type string

const (
	Internet      Type = "INTERNET"
	Meme          Type = "MEME"
	ViralSound    Type = "VIRAL_SOUND"
	ViralMoment   Type = "VIRAL_MOMENT"
	Participatory Type = "PARTICIPATORY"
	Seasonal      Type = "SEASONAL"

	MaxEvidence  = 32
	MaxTextBytes = 2048
)

type Classification struct {
	Primary    Type
	Secondary  []Type
	Supporting int
}

type rule struct {
	kind     Type
	explicit []string
	context  []string
}

var rules = []rule{
	{
		kind: Seasonal,
		explicit: []string{
			"vlogmas",
			"inktober",
			"movember",
			"advent calendar challenge",
		},
		context: []string{
			"annual creator challenge",
			"december daily vlogs",
			"holiday video challenge",
			"seasonal creator trend",
		},
	},
	{
		kind: Participatory,
		explicit: []string{
			"spotify wrapped twin",
			"wrapped twin",
			"photo dump challenge",
			"duet challenge",
			"dance challenge",
			"creator challenge",
			"everyone is sharing their",
			"show me your",
			"pass the phone challenge",
		},
		context: []string{
			"join the challenge",
			"trying this challenge",
			"participating in",
			"doing the trend",
			"my version of",
		},
	},
	{
		kind: ViralSound,
		explicit: []string{
			"viral sound",
			"trending sound",
			"viral audio",
			"trending audio",
			"sound trend",
			"audio trend",
			"lip sync trend",
			"fergie sound",
		},
		context: []string{
			"using this sound",
			"using the original audio",
			"remix videos",
			"everyone using this audio",
		},
	},
	{
		kind: Meme,
		explicit: []string{
			"meme",
			"memes",
			"meme format",
			"reaction meme",
			"reaction image",
			"viral meme",
			"copypasta",
		},
		context: []string{
			"meme template",
			"reaction gif",
			"everyone making edits",
			"caption this",
		},
	},
	{
		kind: ViralMoment,
		explicit: []string{
			"went viral",
			"viral moment",
			"viral clip",
			"viral video",
			"viral interview",
			"viral livestream",
			"viral reaction",
			"viral baby naming",
		},
		context: []string{
			"everyone talking about this clip",
			"internet cannot stop talking",
			"video spreading online",
			"clip circulating online",
		},
	},
}

func normalize(value string) string {
	if len(value) > MaxTextBytes {
		value = value[:MaxTextBytes]
	}

	var out strings.Builder

	out.Grow(len(value))

	space := true

	for _, r := range value {
		if unicode.IsLetter(r) ||
			unicode.IsNumber(r) {
			out.WriteRune(
				unicode.ToLower(r),
			)

			space = false
		} else if !space {
			out.WriteByte(' ')
			space = true
		}
	}

	return " " +
		strings.TrimSpace(out.String()) +
		" "
}

func containsPhrase(
	normalized string,
	phrase string,
) bool {
	return strings.Contains(
		normalized,
		" "+phrase+" ",
	)
}

func matches(
	normalized string,
	phrases []string,
) bool {
	for _, phrase := range phrases {
		if containsPhrase(
			normalized,
			phrase,
		) {
			return true
		}
	}

	return false
}

func evidenceText(
	signal model.Signal,
) string {
	if signal.ClusterText != "" {
		return signal.ClusterText
	}

	if signal.Title != "" {
		return signal.Title
	}

	return signal.Text
}

func contextOnly(
	signal model.Signal,
) bool {
	return signal.DiscoveryChannel == "wikipedia" ||
		signal.Source.Domain == "wikipedia.org"
}

func evidenceIdentity(
	signal model.Signal,
) string {
	// A single account repeating the same classification
	// cue does not manufacture additional support.
	switch signal.DiscoveryChannel {
	case "bluesky", "mastodon":
		if signal.AuthorID != "" &&
			len(signal.AuthorID) <= 512 {
			return signal.DiscoveryChannel +
				":" +
				signal.AuthorID
		}
	}

	if signal.Source.Domain == "bsky.app" &&
		signal.AuthorID != "" &&
		len(signal.AuthorID) <= 512 {
		return "bluesky:" +
			signal.AuthorID
	}

	if signal.Source.Domain != "" &&
		len(signal.Source.Domain) <= 253 {
		return "publisher:" +
			signal.Source.Domain
	}

	return ""
}

func hasNegatedCue(
	normalized string,
) bool {
	for _, phrase := range []string{
		"not a meme",
		"not a viral sound",
		"not a viral video",
		"not a trend",
		"did not go viral",
	} {
		if containsPhrase(
			normalized,
			phrase,
		) {
			return true
		}
	}

	return false
}

// Classify is deterministic and bounded. A classification is
// a descriptive label, not confirmation that a trend is real.
func Classify(
	title string,
	values []model.Signal,
) Classification {
	result := Classification{
		Primary: Internet,
	}

	normalizedTitle := normalize(title)

	eligible := make(
		[]model.Signal,
		0,
		MaxEvidence,
	)

	for _, value := range values {
		if len(eligible) == MaxEvidence {
			break
		}

		if contextOnly(value) {
			continue
		}

		eligible = append(
			eligible,
			value,
		)
	}

	for _, candidate := range rules {
		seen := map[string]bool{}

		titleMatches := matches(
			normalizedTitle,
			candidate.explicit,
		) && !hasNegatedCue(
			normalizedTitle,
		)

		for _, signal := range eligible {
			identity := evidenceIdentity(
				signal,
			)

			if identity == "" ||
				seen[identity] {
				continue
			}

			text := normalize(
				evidenceText(signal),
			)

			if hasNegatedCue(text) {
				continue
			}

			if matches(
				text,
				candidate.explicit,
			) || matches(
				text,
				candidate.context,
			) {
				seen[identity] = true
			}
		}

		supporting := len(seen)

		// Require either:
		//
		// 1. An explicit trend-title cue supported by genuine
		//    source evidence; or
		// 2. Two independently identified supporting sources.
		//
		// A title by itself is never enough.
		accepted :=
			(titleMatches && supporting >= 1) ||
				supporting >= 2

		if !accepted {
			continue
		}

		if result.Primary == Internet {
			result.Primary = candidate.kind
			result.Supporting = supporting
		} else {
			result.Secondary = append(
				result.Secondary,
				candidate.kind,
			)
		}
	}

	return result
}
