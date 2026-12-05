package scanner

import (
	"crypto/sha256"
	"math"
	"strings"
	"time"

	"github.com/chrisbirster/trendinary/internal/culture"
	"github.com/chrisbirster/trendinary/internal/engine"
	"github.com/chrisbirster/trendinary/internal/model"
	"github.com/chrisbirster/trendinary/internal/socialattention"
)

const (
	maxCulturalEvidence       = 64
	maxCulturalTopicKeys      = 256
	maxCulturalActorKeys      = 1024
	maxCulturalRankingActors  = 8
	minCulturalRankingActors  = 4
	maxCulturalShortlistBonus = 48
	maxCulturalAttentionLift  = 0.12

	culturalCurrentWindow = 12 * time.Minute
)

type culturalAttention struct {
	Classification culture.Classification

	SharedActors int
	SharedKey    socialattention.Key

	Saturated bool
}

type culturalActorKey struct {
	Key   socialattention.Key
	Actor [32]byte
}

func isCulturalSocial(
	signal model.Signal,
) bool {
	channel := strings.ToLower(
		strings.TrimSpace(
			signal.DiscoveryChannel,
		),
	)

	domain := strings.ToLower(
		strings.TrimSpace(
			signal.Source.Domain,
		),
	)

	return channel == "bluesky" ||
		domain == "bsky.app" ||
		channel == "mastodon"
}

func culturalActorIdentity(
	signal model.Signal,
) (string, bool) {
	actor := strings.TrimSpace(
		signal.AuthorID,
	)

	if actor == "" || len(actor) > 512 {
		return "", false
	}

	channel := strings.ToLower(
		strings.TrimSpace(
			signal.DiscoveryChannel,
		),
	)

	domain := strings.ToLower(
		strings.TrimSpace(
			signal.Source.Domain,
		),
	)

	switch {
	case channel == "bluesky" ||
		domain == "bsky.app":
		return "bluesky:" + actor, true

	case channel == "mastodon":
		return "mastodon:" + actor, true

	default:
		return "", false
	}
}

func culturalText(
	signal model.Signal,
) string {
	text := signal.Text

	if len(text) > socialattention.MaxTextBytes {
		text = text[:socialattention.MaxTextBytes]
	}

	return strings.TrimSpace(
		strings.ToValidUTF8(text, ""),
	)
}

func culturalContentHash(
	text string,
) [32]byte {
	normalized := strings.ToLower(
		strings.Join(
			strings.Fields(text),
			" ",
		),
	)

	return sha256.Sum256(
		[]byte(normalized),
	)
}

func culturalObservationTime(
	signal model.Signal,
	now time.Time,
) bool {
	if len(signal.PublishedAt) > 64 {
		return false
	}

	at, err := time.Parse(
		time.RFC3339Nano,
		signal.PublishedAt,
	)

	if err != nil {
		return false
	}

	age := now.Sub(at)

	return age >= 0 &&
		age < culturalCurrentWindow
}

// culturalAttentionForCluster evaluates observed social
// participation in an existing cluster.
//
// It does not create clusters, modify source evidence,
// estimate platform-wide popularity, or manufacture
// engagement.
//
// Classification is descriptive. The ranking adjustment
// depends on observed shared participation, not category.
func culturalAttentionForCluster(
	cluster engine.Cluster,
	now time.Time,
) culturalAttention {
	result := culturalAttention{
		Classification: culture.Classify(
			clusterName(cluster),
			cluster.Signals,
		),
	}

	// Fail closed for oversized clusters rather than
	// treating a truncated sample as complete evidence.
	if len(cluster.Signals) > maxCulturalEvidence {
		result.Saturated = true
		return result
	}

	seenPosts := make(
		map[[32]byte]struct{},
		maxCulturalEvidence,
	)

	seenContent := make(
		map[[32]byte]struct{},
		maxCulturalEvidence,
	)

	actors := make(
		map[culturalActorKey]struct{},
	)

	counts := make(
		map[socialattention.Key]int,
	)

	for _, signal := range cluster.Signals {
		if !isCulturalSocial(signal) ||
			isLowInformationSocial(signal) ||
			!culturalObservationTime(signal, now) {
			continue
		}

		if signal.ID == "" ||
			len(signal.ID) > 1024 {
			continue
		}

		actor, ok := culturalActorIdentity(
			signal,
		)

		if !ok {
			continue
		}

		text := culturalText(signal)

		if text == "" {
			continue
		}

		postHash := sha256.Sum256(
			[]byte(signal.ID),
		)

		if _, exists := seenPosts[postHash]; exists {
			continue
		}

		contentHash := culturalContentHash(
			text,
		)

		if _, exists := seenContent[contentHash]; exists {
			continue
		}

		seenPosts[postHash] = struct{}{}
		seenContent[contentHash] = struct{}{}

		actorHash := sha256.Sum256(
			[]byte(actor),
		)

		extraction := socialattention.Extract(
			text,
		)

		for _, key := range extraction.Keys() {
			if key.Value == "" ||
				len(key.Value) >
					socialattention.MaxKeyBytes {
				continue
			}

			if _, exists := counts[key]; !exists {
				if len(counts) >= maxCulturalTopicKeys {
					result.Saturated = true
					result.SharedActors = 0
					result.SharedKey = socialattention.Key{}
					return result
				}

				counts[key] = 0
			}

			association := culturalActorKey{
				Key:   key,
				Actor: actorHash,
			}

			if _, exists := actors[association]; exists {
				continue
			}

			if len(actors) >= maxCulturalActorKeys {
				result.Saturated = true
				result.SharedActors = 0
				result.SharedKey = socialattention.Key{}
				return result
			}

			actors[association] = struct{}{}

			counts[key]++
		}
	}

	// Use only the strongest shared reference.
	//
	// Multiple aliases for the same activity must not
	// produce multiple ranking adjustments.
	for key, count := range counts {
		if count > result.SharedActors ||
			(count == result.SharedActors &&
				key.String() <
					result.SharedKey.String()) {

			result.SharedActors = count
			result.SharedKey = key
		}
	}

	return result
}

func culturalShortlistBonus(
	attention culturalAttention,
) int {
	if attention.Saturated ||
		attention.SharedActors <
			minCulturalRankingActors {
		return 0
	}

	actors := min(
		attention.SharedActors,
		maxCulturalRankingActors,
	)

	// Six shortlist-weight units per observed account.
	//
	// This adjustment is smaller than the existing
	// 65-unit independent-platform contribution.
	return min(
		actors*6,
		maxCulturalShortlistBonus,
	)
}

// adjustCulturalAttention adds a bounded participation
// contribution to the normalized attention dimension.
//
// It does not alter raw engagement, baseline measurements,
// novelty, confidence or publisher/platform counts.
func adjustCulturalAttention(
	base float64,
	attention culturalAttention,
) float64 {
	if math.IsNaN(base) ||
		math.IsInf(base, 0) {
		return 0
	}

	base = math.Max(
		0,
		math.Min(1, base),
	)

	if attention.Saturated ||
		attention.SharedActors <
			minCulturalRankingActors {
		return base
	}

	actors := min(
		attention.SharedActors,
		maxCulturalRankingActors,
	)

	participation := float64(actors) /
		float64(maxCulturalRankingActors)

	// The adjustment shrinks as existing measured
	// attention approaches saturation.
	lift := maxCulturalAttentionLift *
		participation *
		(1 - base)

	return math.Min(
		1,
		base+lift,
	)
}
