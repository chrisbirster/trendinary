package socialattention

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chrisbirster/trendinary/internal/model"
)

const (
	MaxObservations      = 1500
	MaxAttentionKeys     = 4096
	MaxActorAssociations = 16384
	BucketCount          = 12
	BucketDuration       = 2 * time.Minute
	WindowDuration       = BucketCount * BucketDuration
	ComparisonDuration   = WindowDuration / 2
	MaxPromotedTopics    = 5
	MaxTopicObservations = 8
	MaxPromotedSignals   = MaxPromotedTopics * MaxTopicObservations

	MinCurrentActors = 4
	MinGrowthRatio   = 1.5
	MinActorGrowth   = 2
)

type Topic struct {
	Key             Key
	CurrentActors   int
	PreviousActors  int
	Acceleration    float64
	EvidenceIndexes []int
}

type Report struct {
	Topics            []Topic
	Observations      int
	DistinctKeys      int
	ActorAssociations int
	DuplicatePosts    int
	DuplicateContent  int
	DroppedKeys       int
	DroppedActors     int
	ObservationBudgetExceeded bool
}

type actorKey struct {
	topic uint32
	actor uint64
}

type actorState struct {
	buckets uint16
}

type topicState struct {
	key       Key
	current   int
	previous  int
	evidence  [MaxTopicObservations]int
	evidenceN int
}

// hash64 is used only for bounded in-memory deduplication.
// It does not create durable identities or authorization tokens.
func hash64(value string) uint64 {
	digest := sha256.Sum256([]byte(value))

	return binary.LittleEndian.Uint64(
		digest[:8],
	)
}

// ParticipationPlatform identifies only eligible individual social posts.
// Aggregate tags, search trends and publication metadata are not actors.
func ParticipationPlatform(signal model.Signal) string {
	channel := strings.ToLower(strings.TrimSpace(signal.DiscoveryChannel))
	domain := strings.ToLower(strings.TrimSpace(signal.Source.Domain))
	if channel == "mastodon" || domain == "mastodon" {
		if strings.HasPrefix(signal.ID, "mastodon-status:") {
			return "mastodon"
		}
		return ""
	}
	if channel == "bluesky" || domain == "bsky.app" {
		return "bluesky"
	}
	return ""
}

func validIdentity(value string, max int) bool {
	return value != "" && len(value) <= max && utf8.ValidString(value) &&
		strings.TrimSpace(value) == value && !strings.ContainsRune(value, 0)
}

// ParticipationPostKey is an ephemeral comparison key, not a persisted ID.
func ParticipationPostKey(signal model.Signal) string {
	platform := ParticipationPlatform(signal)
	if platform == "" || !validIdentity(signal.ID, 1024) {
		return ""
	}
	return platform + ":" + signal.ID
}

// ParticipationActorKey counts stable accounts, not unique people.
func ParticipationActorKey(signal model.Signal) string {
	platform := ParticipationPlatform(signal)
	if platform == "" || !validIdentity(signal.AuthorID, 512) {
		return ""
	}
	return platform + ":" + signal.AuthorID
}

func socialObservation(signal model.Signal) bool {
	return ParticipationPlatform(signal) != ""
}

func observationActor(signal model.Signal) string {
	return ParticipationActorKey(signal)
}

func observationTime(
	signal model.Signal,
) (time.Time, bool) {
	if len(signal.PublishedAt) > 64 {
		return time.Time{}, false
	}
	at, err := time.Parse(
		time.RFC3339Nano,
		signal.PublishedAt,
	)

	if err != nil {
		return time.Time{}, false
	}

	return at.UTC(), true
}

func contentFingerprint(text string) uint64 {
	// Exact normalized duplicate detection is deliberately
	// conservative. Identical copied posts do not manufacture
	// multiple independent observations.
	text = strings.ToLower(
		boundedText(text),
	)

	text = strings.Join(
		strings.Fields(text),
		" ",
	)

	if text == "" {
		return 0
	}

	return hash64(text)
}

func comparisonBucket(
	now time.Time,
	at time.Time,
) (int, bool) {
	age := now.Sub(at)

	if age < 0 ||
		age >= WindowDuration {
		return 0, false
	}

	return int(
		age / BucketDuration,
	), true
}

func currentMask() uint16 {
	return (1 << (BucketCount / 2)) - 1
}

func previousMask() uint16 {
	return ((1 << BucketCount) - 1) ^
		currentMask()
}

func Acceleration(
	current int,
	previous int,
) float64 {
	if previous < 0 || current < MinCurrentActors ||
		current-previous < MinActorGrowth {
		return 0
	}

	// Smoothing prevents zero prior observations from
	// being described as infinite growth.
	ratio := float64(current+1) /
		float64(previous+1)

	if ratio < MinGrowthRatio {
		return 0
	}

	// A single topic may not create an unbounded ranking bonus.
	return math.Min(ratio, 8)
}

type indexedObservation struct {
	index int
	at    time.Time
}

// Analyze discovers attention patterns within a retained sample.
//
// It is pure and scan-local: there are no background workers, database
// operations, network requests or long-lived caches.
//
// Input must contain genuine normalized observations. No synthetic
// model.Signal objects are produced.
func Analyze(
	values []model.Signal,
	now time.Time,
) Report {
	now = now.UTC()

	report := Report{}

	// Retain at most MaxObservations valid social observations.
	//
	// This scanner receives a pre-bounded recent window, but enforce
	// the same contract here so callers cannot accidentally expand
	// the attention analyzer's working set.
	indexes := make(
		[]indexedObservation,
		0,
		MaxObservations,
	)

	seenIDs := make(
		map[uint64]struct{},
		MaxObservations,
	)

	for index := len(values) - 1; index >= 0; index-- {
		signal := values[index]

		postKey := ParticipationPostKey(signal)
		if postKey == "" || observationActor(signal) == "" {
			continue
		}

		at, ok := observationTime(signal)

		if !ok {
			continue
		}

		if _, ok := comparisonBucket(now, at); !ok {
			continue
		}

		id := hash64(postKey)

		if _, exists := seenIDs[id]; exists {
			report.DuplicatePosts++
			continue
		}

		if len(indexes) == MaxObservations {
			report.ObservationBudgetExceeded = true
			break
		}
		seenIDs[id] = struct{}{}

		indexes = append(
			indexes,
			indexedObservation{
				index: index,
				at:    at,
			},
		)
	}

	// Prefer recent evidence when the distinct-topic budget fills.
	// Stable tie-breaking makes offline replay deterministic.
	sort.SliceStable(indexes, func(i, j int) bool {
		if indexes[i].at.Equal(indexes[j].at) {
			return ParticipationPostKey(values[indexes[i].index]) <
				ParticipationPostKey(values[indexes[j].index])
		}

		return indexes[i].at.After(indexes[j].at)
	})

	topicIDs := make(
		map[Key]uint32,
		MaxAttentionKeys,
	)

	topics := make(
		[]topicState,
		0,
		MaxAttentionKeys,
	)

	actors := make(
		map[actorKey]actorState,
		MaxActorAssociations,
	)

	seenContent := make(
		map[uint64]struct{},
		MaxObservations,
	)

	for _, observation := range indexes {
		signal := values[observation.index]

		fingerprint := contentFingerprint(
			signal.Text,
		)

		if fingerprint == 0 {
			continue
		}

		if _, exists := seenContent[fingerprint]; exists {
			report.DuplicateContent++
			continue
		}

		seenContent[fingerprint] = struct{}{}

		report.Observations++

		bucket, ok := comparisonBucket(
			now,
			observation.at,
		)

		if !ok {
			continue
		}

		extracted := Extract(signal.Text)

		actor := hash64(
			observationActor(signal),
		)

		bit := uint16(1) << bucket

		isCurrent := bit&currentMask() != 0

		for _, key := range extracted.Keys() {
			id, exists := topicIDs[key]

			if !exists {
				if len(topics) >= MaxAttentionKeys {
					report.DroppedKeys++
					continue
				}

				id = uint32(len(topics))

				topicIDs[key] = id

				topics = append(
					topics,
					topicState{
						key: key,
					},
				)
			}

			association := actorKey{
				topic: id,
				actor: actor,
			}

			previousState, exists :=
				actors[association]

			if !exists &&
				len(actors) >= MaxActorAssociations {
				report.DroppedActors++
				continue
			}

			newMask :=
				previousState.buckets | bit

			if newMask == previousState.buckets {
				continue
			}

			actors[association] = actorState{
				buckets: newMask,
			}

			state := &topics[id]

			firstCurrent :=
				previousState.buckets&currentMask() == 0 &&
					newMask&currentMask() != 0

			firstPrevious :=
				previousState.buckets&previousMask() == 0 &&
					newMask&previousMask() != 0

			if firstCurrent {
				state.current++
			}

			if firstPrevious {
				state.previous++
			}

			// A representative post is retained only for the first
			// occurrence of this account in the current comparison
			// window. Multiple posts from one account cannot occupy
			// all of the representative evidence slots.
			if isCurrent &&
				firstCurrent &&
				state.evidenceN < MaxTopicObservations {
				state.evidence[state.evidenceN] =
					observation.index

				state.evidenceN++
			}
		}
	}

	report.DistinctKeys = len(topics)
	report.ActorAssociations = len(actors)

	// Saturated indexes produce a biased comparison: recent
	// observations were admitted first, so older evidence may
	// have been dropped. Fail closed rather than claiming that
	// resource exhaustion represents acceleration.
	if report.ObservationBudgetExceeded || report.DroppedKeys > 0 ||
		report.DroppedActors > 0 {
		return report
	}

	eligible := make(
		[]Topic,
		0,
		min(len(topics), MaxAttentionKeys),
	)

	for _, state := range topics {
		acceleration := Acceleration(
			state.current,
			state.previous,
		)

		if acceleration == 0 {
			continue
		}

		evidence := append(
			[]int(nil),
			state.evidence[:state.evidenceN]...,
		)

		eligible = append(
			eligible,
			Topic{
				Key:             state.key,
				CurrentActors:   state.current,
				PreviousActors:  state.previous,
				Acceleration:    acceleration,
				EvidenceIndexes: evidence,
			},
		)
	}

	sort.SliceStable(
		eligible,
		func(i, j int) bool {
			left := eligible[i]
			right := eligible[j]

			leftWeight :=
				float64(left.CurrentActors) *
					left.Acceleration

			rightWeight :=
				float64(right.CurrentActors) *
					right.Acceleration

			if leftWeight != rightWeight {
				return leftWeight > rightWeight
			}

			if left.CurrentActors != right.CurrentActors {
				return left.CurrentActors >
					right.CurrentActors
			}

			return left.Key.String() <
				right.Key.String()
		},
	)

	// Related hashtags, phrases and shared URLs frequently describe
	// the same group of posts. Avoid allowing these aliases to occupy
	// all five promotion opportunities.
	used := make(
		map[int]struct{},
		MaxPromotedSignals,
	)

	for _, topic := range eligible {
		overlap := 0

		for _, index := range topic.EvidenceIndexes {
			if _, exists := used[index]; exists {
				overlap++
			}
		}

		if overlap*2 >= len(topic.EvidenceIndexes) {
			continue
		}

		report.Topics = append(
			report.Topics,
			topic,
		)

		for _, index := range topic.EvidenceIndexes {
			used[index] = struct{}{}
		}

		if len(report.Topics) == MaxPromotedTopics {
			break
		}
	}

	return report
}

// Prioritize returns the original observations in a new order.
//
// Accelerating social observations are considered before unrelated
// social posts consume the existing platform flood limit.
//
// No observations are added or removed. IDs, author identities,
// engagement, timestamps, URLs and publisher provenance are unchanged.
func Prioritize(
	values []model.Signal,
	report Report,
) []model.Signal {
	if len(report.Topics) == 0 {
		return values
	}

	selected := make(
		map[int]struct{},
		MaxPromotedSignals,
	)

	out := make(
		[]model.Signal,
		0,
		len(values),
	)

	for _, topic := range report.Topics {
		for _, index := range topic.EvidenceIndexes {
			if index < 0 ||
				index >= len(values) {
				continue
			}

			if _, exists := selected[index]; exists {
				continue
			}

			if len(selected) == MaxPromotedSignals {
				break
			}

			selected[index] = struct{}{}

			out = append(
				out,
				values[index],
			)
		}

		if len(selected) == MaxPromotedSignals {
			break
		}
	}

	for index, signal := range values {
		if _, exists := selected[index]; exists {
			continue
		}

		out = append(out, signal)
	}

	return out
}
