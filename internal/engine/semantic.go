package engine

import (
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/chrisbirster/trendinary/internal/model"
	"github.com/chrisbirster/trendinary/internal/socialattention"
)

var genericEntityTokens = map[string]struct{}{
	"ask": {}, "breaking": {}, "how": {}, "list": {}, "new": {}, "show": {},
	"the": {}, "this": {}, "today": {}, "what": {}, "when": {}, "where": {}, "why": {},
	"more": {}, "less": {}, "yes": {}, "no": {}, "now": {}, "yeah": {}, "yep": {},
	"nope": {}, "okay": {}, "ok": {}, "same": {}, "true": {}, "really": {}, "maybe": {},
}

// ClusterSignalsV2 performs deterministic event resolution directly across
// normalized signals. A signal may join an existing cluster only when it
// matches every signal already in that cluster. This complete-link rule is
// deliberately conservative: it prevents bridge observations (A≈B and B≈C)
// from collapsing unrelated A and C events into one public trend.
func ClusterSignalsV2(input []model.Signal, threshold float64) []Cluster {
	if threshold <= 0 || threshold > 1 {
		threshold = 0.42
	}
	values := append([]model.Signal(nil), input...)
	sort.SliceStable(values, func(i, j int) bool {
		left, right := signalSortKey(values[i]), signalSortKey(values[j])
		return left < right
	})

	features := make([]eventFeatures, len(values))
	for i, signal := range values {
		features[i] = eventFeaturesFor(signal)
	}
	clusters := make([]Cluster, 0, len(values))
	members := make([][]int, 0, len(values))
	for i, signal := range values {
		placed := false
		for index := range clusters {
			matches := true
			for _, member := range members[index] {
				if !sameEventFeatures(features[i], features[member], threshold) {
					matches = false
					break
				}
			}
			if matches {
				clusters[index].Signals = append(clusters[index].Signals, signal)
				members[index] = append(members[index], i)
				placed = true
				break
			}
		}
		if !placed {
			clusters = append(clusters, Cluster{Signals: []model.Signal{signal}})
			members = append(members, []int{i})
		}
	}

	for index := range clusters {
		clusters[index].Key = clusterKey(clusters[index].Signals)
	}
	sort.SliceStable(clusters, func(i, j int) bool {
		if len(clusters[i].Signals) == len(clusters[j].Signals) {
			return clusters[i].Key < clusters[j].Key
		}
		return len(clusters[i].Signals) > len(clusters[j].Signals)
	})
	return clusters
}

func signalSortKey(signal model.Signal) string {
	return strings.Join([]string{
		strings.TrimSpace(signal.PublishedAt),
		strings.TrimSpace(signal.ID),
		strings.ToLower(boundedClusterText(ClusteringText(signal))),
		signal.URL,
		signal.DiscoveryChannel,
		signal.AuthorID,
	}, "\x00")
}

func matchesEntireCluster(signal model.Signal, cluster Cluster, threshold float64) bool {
	if len(cluster.Signals) == 0 {
		return true
	}
	for _, member := range cluster.Signals {
		if !SameEvent(signal, member, threshold) {
			return false
		}
	}
	return true
}

// SameEvent is intentionally inspectable. Domain equality is not evidence: two
// articles from the same publisher can be unrelated and the same event can be
// reported by dozens of different publishers.
func SameEvent(a, b model.Signal, lexicalThreshold float64) bool {
	return sameEventFeatures(eventFeaturesFor(a), eventFeaturesFor(b), lexicalThreshold)
}

type eventFeatures struct {
	terms, entities map[string]struct{}
	published string
	version string
}

func eventFeaturesFor(signal model.Signal) eventFeatures {
	return eventFeatures{terms: SignalTerms(signal), entities: EntityKeys(signal), published: signal.PublishedAt, version: releaseVersion(ClusteringText(signal))}
}

func sameEventFeatures(a, b eventFeatures, lexicalThreshold float64) bool {
	return sameEventEvidence(a.terms, b.terms, a.entities, b.entities, a.version, b.version,
		timeProximity(a.published, b.published), lexicalThreshold)
}

// Both public and cancellable scanner paths use the same decision rule.
// Version evidence is separate from canonical terms to avoid rekeying topics.
func sameEventEvidence(termsA, termsB, entitiesA, entitiesB map[string]struct{}, versionA, versionB string, proximity, lexicalThreshold float64) bool {
	lexical := similarity(termsA, termsB)
	shared := 0
	for term := range termsA {
		if _, ok := termsB[term]; ok {
			shared++
		}
	}
	sharedEntity := hasSharedKey(entitiesA, entitiesB)
	// Explicit release versions can corroborate a shared product name
	// even when ordinary lexical terms discard single-digit numbers.
	// Require actual near-in-time timestamps and a shared named term.
	if len(termsA) > 1 && len(termsB) > 1 && shared < 2 {
		if shared != 1 || !sharedEntity || proximity < .8 ||
			versionA == "" || versionA != versionB {
			return false
		}
		for term := range termsA {
			if _, ok := termsB[term]; !ok {
				continue
			}
			_, left := entitiesA["name:"+term]
			_, right := entitiesB["name:"+term]
			return left && right
		}
		return false
	}
	if lexical >= lexicalThreshold {
		return true
	}
	overlap := overlapCoefficient(termsA, termsB)
	entity := similarity(entitiesA, entitiesB)
	score := lexical*.25 + overlap*.40 + entity*.25 + proximity*.10
	if sharedEntity && overlap >= .20 {
		score += .15
	}
	if score > 1 {
		score = 1
	}
	return score >= .52 && (overlap >= .20 || entity >= .34)
}

func hasSharedKey(a, b map[string]struct{}) bool {
	for key := range a {
		if _, ok := b[key]; ok {
			return true
		}
	}
	return false
}

func timeProximity(a, b string) float64 {
	left, lok := parseSignalTime(a)
	right, rok := parseSignalTime(b)
	if !lok || !rok {
		return 0
	}
	delta := left.Sub(right)
	if delta < 0 {
		delta = -delta
	}
	switch {
	case delta <= 2*time.Hour:
		return 1
	case delta <= 6*time.Hour:
		return .8
	case delta <= 24*time.Hour:
		return .55
	case delta <= 72*time.Hour:
		return .2
	default:
		return 0
	}
}

func parseSignalTime(value string) (time.Time, bool) {
	if value == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339, time.RFC3339Nano} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC(), true
		}
	}
	return time.Time{}, false
}

// EntityKeys extracts only semantic hints from the event text: hashtags and
// capitalized name phrases. Publisher domains and URL paths are provenance and
// are deliberately excluded from event similarity.
func EntityKeys(signal model.Signal) map[string]struct{} {
	out := map[string]struct{}{}
	text := boundedClusterText(ClusteringText(signal))
	words := strings.Fields(text)
	phrase := []string{}
	flush := func() {
		if len(phrase) > 0 {
			joined := strings.ToLower(strings.Join(phrase, " "))
			if len(phrase) == 1 {
				if _, generic := genericEntityTokens[joined]; generic {
					phrase = phrase[:0]
					return
				}
			}
			if len(joined) >= 3 && len(joined) <= 192 && len(out) < 32 {
				out["name:"+joined] = struct{}{}
			}
			phrase = phrase[:0]
		}
	}
	for _, raw := range words {
		trimmed := strings.Trim(raw, ".,:;!?()[]{}\"'`“”")
		if strings.HasPrefix(trimmed, "#") && len(trimmed) > 1 && len(trimmed) <= 49 && len(out) < 32 {
			out["tag:"+canonicalToken(trimmed)] = struct{}{}
		}
		if startsUpper(trimmed) && !allUpperNoise(trimmed) && len(trimmed) <= 48 && len(phrase) < 4 {
			phrase = append(phrase, trimmed)
		} else {
			flush()
		}
	}
	flush()
	// M4 textual references are entity hints only, never standalone
	// evidence that two events are equivalent. Link keys are excluded.
	extracted := socialattention.Extract(text)
	for _, tag := range extracted.Hashtags {
		if len(out) < 32 {
			out["tag:"+tag] = struct{}{}
		}
	}
	for _, phrase := range extracted.Phrases {
		if len(out) >= 32 {
			break
		}
		// Require an explicit textual marker before admitting phrase hints;
		// ordinary n-grams must not become named entities.
		compact := strings.ReplaceAll(phrase, " ", "")
		explicit := false
		for _, tag := range extracted.Hashtags {
			if strings.ReplaceAll(tag, "_", "") == compact {
				explicit = true
				break
			}
		}
		if !explicit {
			lower := strings.ToLower(text)
			explicit = strings.Contains(lower, "\""+phrase+"\"") || strings.Contains(lower, "“"+phrase+"”")
		}
		if explicit {
			out["name:"+phrase] = struct{}{}
		}
	}
	return out
}

func startsUpper(value string) bool {
	for _, r := range value {
		if unicode.IsLetter(r) {
			return unicode.IsUpper(r)
		}
	}
	return false
}

func allUpperNoise(value string) bool {
	letters, upper := 0, 0
	for _, r := range value {
		if unicode.IsLetter(r) {
			letters++
			if unicode.IsUpper(r) {
				upper++
			}
		}
	}
	return letters <= 1 || upper == letters && letters <= 3
}
