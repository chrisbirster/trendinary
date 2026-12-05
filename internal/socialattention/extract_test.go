package socialattention

import (
	"strings"
	"testing"
)

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}

	return false
}

func TestExtractVlogmasHashtag(t *testing.T) {
	got := Extract(
		"December creator videos are back! #Vlogmas #VLOGMAS #fyp",
	)

	if !contains(got.Hashtags, "vlogmas") {
		t.Fatalf("missing Vlogmas: %+v", got)
	}

	if len(got.Hashtags) != 1 {
		t.Fatalf(
			"duplicate or generic hashtag retained: %+v",
			got.Hashtags,
		)
	}
}

func TestExtractSpotifyWrappedPhrase(t *testing.T) {
	got := Extract(
		"Finding my Spotify Wrapped twin this year",
	)

	if !contains(
		got.Phrases,
		"spotify wrapped twin",
	) {
		t.Fatalf(
			"missing participatory phrase: %+v",
			got.Phrases,
		)
	}
}

func TestExtractMemePhrase(t *testing.T) {
	got := Extract(
		"Pink sweater crash out lady memes are everywhere",
	)

	if !contains(
		got.Phrases,
		"pink sweater crash",
	) {
		t.Fatalf(
			"missing meme phrase: %+v",
			got.Phrases,
		)
	}
}

func TestExtractSoundReference(t *testing.T) {
	got := Extract(
		"Fergie sound remix videos are taking over",
	)

	if !contains(
		got.Phrases,
		"fergie sound remix",
	) {
		t.Fatalf(
			"missing sound phrase: %+v",
			got.Phrases,
		)
	}
}

func TestExtractPublicLinks(t *testing.T) {
	got := Extract(
		"Watch https://www.example.com/video/123?utm_source=test#fragment " +
			"and https://example.com/video/123",
	)

	if len(got.Links) != 1 ||
		got.Links[0] != "example.com/video/123" {
		t.Fatalf(
			"unexpected canonical links: %+v",
			got.Links,
		)
	}
}

func TestExtractYouTubeVideoIdentity(t *testing.T) {
	got := Extract(
		"See https://youtu.be/abc123 " +
			"https://www.youtube.com/watch?v=abc123&utm_source=test",
	)

	if len(got.Links) != 1 ||
		got.Links[0] != "youtube.com/watch?v=abc123" {
		t.Fatalf(
			"YouTube identity lost: %+v",
			got.Links,
		)
	}
}

func TestDifferentVideosRemainDifferent(t *testing.T) {
	got := Extract(
		"https://youtube.com/watch?v=video1 " +
			"https://youtube.com/watch?v=video2",
	)

	if len(got.Links) != 2 {
		t.Fatalf(
			"distinct video identities collapsed: %+v",
			got.Links,
		)
	}
}

func TestExtractRejectsLocalAndCredentialURLs(t *testing.T) {
	got := Extract(
		"http://127.0.0.1/private " +
			"http://localhost/private " +
			"https://user:password@example.com/path " +
			"http://192.168.0.5/video " +
			"https://example.com/",
	)

	if len(got.Links) != 0 {
		t.Fatalf(
			"unexpected retained links: %+v",
			got.Links,
		)
	}
}

func TestGenericPhrasesAreIgnored(t *testing.T) {
	got := Extract(
		"lol yes this is so good thanks you",
	)

	if len(got.Phrases) != 0 {
		t.Fatalf(
			"generic phrase retained: %+v",
			got.Phrases,
		)
	}
}

func TestURLDoesNotBecomePhrase(t *testing.T) {
	got := Extract(
		"https://example.com/very/interesting/viral/video",
	)

	if len(got.Phrases) != 0 {
		t.Fatalf(
			"URL became semantic phrase: %+v",
			got.Phrases,
		)
	}
}

func TestExtractBudgets(t *testing.T) {
	input := strings.Repeat(
		"#culture #creator #memes #music "+
			"#television #movies #gaming #fashion "+
			"#celebrity #extra "+
			"https://example.com/a "+
			"https://example.com/b "+
			"https://example.com/c "+
			"https://example.com/d "+
			"https://example.com/e ",
		1000,
	)

	got := Extract(input)

	if len(got.Hashtags) > MaxHashtags ||
		len(got.Links) > MaxLinks ||
		len(got.Phrases) > MaxPhrases {
		t.Fatalf(
			"extraction exceeded limits: %+v",
			got,
		)
	}

	for _, key := range got.Keys() {
		if len(key.Value) > MaxKeyBytes {
			t.Fatalf(
				"oversized key: %+v",
				key,
			)
		}
	}
}

func TestExtractHandlesInvalidUTF8(t *testing.T) {
	input := strings.Repeat(
		"é",
		1023,
	) + "\xff#vlogmas"

	got := Extract(input)

	if len(got.Keys()) >
		MaxHashtags+MaxLinks+MaxPhrases {
		t.Fatal(
			"invalid UTF-8 exceeded extraction budget",
		)
	}
}

func TestOversizedHashtagIsRejected(t *testing.T) {
	got := Extract(
		"#" + strings.Repeat("a", 1000),
	)

	if len(got.Hashtags) != 0 {
		t.Fatalf(
			"oversized hashtag retained: %+v",
			got.Hashtags,
		)
	}
}

func TestHashtagCannotStartInsideWord(t *testing.T) {
	got := Extract(
		"ordinary#vlogmas",
	)

	if len(got.Hashtags) != 0 {
		t.Fatalf(
			"embedded hashtag accepted: %+v",
			got.Hashtags,
		)
	}
}

func BenchmarkExtract(b *testing.B) {
	input :=
		"Finding my Spotify Wrapped twin this December " +
			"#SpotifyWrapped #Vlogmas " +
			"https://example.com/video/123"

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = Extract(input)
	}
}
