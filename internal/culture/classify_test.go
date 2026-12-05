package culture

import (
	"fmt"
	"strings"
	"testing"

	"github.com/chrisbirster/trendinary/internal/model"
)

func evidence(
	actor string,
	text string,
) model.Signal {
	return model.Signal{
		ID: actor + ":" + text,

		Source: model.Source{
			Name:   "Bluesky",
			Domain: "bsky.app",
		},

		DiscoveryChannel: "bluesky",
		AuthorID:         actor,
		Text:             text,
	}
}

func TestCultureClassificationExamples(t *testing.T) {
	tests := []struct {
		name  string
		title string
		text  string
		want  Type
	}{
		{
			name:  "seasonal",
			title: "Vlogmas",
			text:  "Creators are preparing Vlogmas videos.",
			want:  Seasonal,
		},
		{
			name:  "participatory",
			title: "Spotify Wrapped twin",
			text:  "I found my Spotify Wrapped twin!",
			want:  Participatory,
		},
		{
			name:  "viral sound",
			title: "Fergie sound",
			text:  "Everyone keeps using this Fergie sound.",
			want:  ViralSound,
		},
		{
			name:  "meme",
			title: "Pink sweater crash out memes",
			text:  "The pink sweater reaction meme keeps spreading.",
			want:  Meme,
		},
		{
			name:  "viral moment",
			title: "Baby naming viral moment",
			text:  "The baby naming clip went viral online.",
			want:  ViralMoment,
		},
		{
			name:  "ordinary technology",
			title: "New database release",
			text:  "The database now supports new indexes.",
			want:  Internet,
		},
		{
			name:  "ordinary news",
			title: "City council approves budget",
			text:  "The council approved its new budget.",
			want:  Internet,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := Classify(
				test.title,
				[]model.Signal{
					evidence(
						"did:plc:one",
						test.text,
					),
				},
			)

			if got.Primary != test.want {
				t.Fatalf(
					"got %s, want %s",
					got.Primary,
					test.want,
				)
			}
		})
	}
}

func TestTitleAloneCannotClassify(t *testing.T) {
	got := Classify(
		"Viral meme",
		nil,
	)

	if got.Primary != Internet {
		t.Fatal(
			"title alone manufactured classification",
		)
	}
}

func TestTwoActorsCanClassifyUnlabeledTopic(
	t *testing.T,
) {
	got := Classify(
		"Pink sweater",
		[]model.Signal{
			evidence(
				"did:plc:one",
				"Everyone is making a pink sweater meme.",
			),
			evidence(
				"did:plc:two",
				"The reaction meme is spreading.",
			),
		},
	)

	if got.Primary != Meme {
		t.Fatalf(
			"expected meme, got %+v",
			got,
		)
	}
}

func TestOneActorCannotCreateMultipleSupport(
	t *testing.T,
) {
	got := Classify(
		"Pink sweater",
		[]model.Signal{
			evidence(
				"did:plc:one",
				"This is an amazing meme.",
			),
			evidence(
				"did:plc:one",
				"Another example of this meme.",
			),
		},
	)

	if got.Primary != Internet {
		t.Fatal(
			"one actor manufactured corroboration",
		)
	}
}

func TestSubstringDoesNotTriggerMeme(t *testing.T) {
	got := Classify(
		"Memex software",
		[]model.Signal{
			evidence(
				"did:plc:one",
				"Memex software is being updated.",
			),
		},
	)

	if got.Primary != Internet {
		t.Fatal(
			"substring manufactured classification",
		)
	}
}

func TestMedicalViralDoesNotTriggerCulture(t *testing.T) {
	got := Classify(
		"Viral infection study",
		[]model.Signal{
			evidence(
				"did:plc:one",
				"Researchers published a viral infection study.",
			),
		},
	)

	if got.Primary != Internet {
		t.Fatal(
			"medical use of viral misclassified",
		)
	}
}

func TestSoundEngineeringIsNotViralSound(t *testing.T) {
	got := Classify(
		"Sound engineering",
		[]model.Signal{
			evidence(
				"did:plc:one",
				"Sound engineering improvements.",
			),
		},
	)

	if got.Primary != Internet {
		t.Fatal(
			"ordinary sound discussion misclassified",
		)
	}
}

func TestNegatedClassification(t *testing.T) {
	got := Classify(
		"Not a meme",
		[]model.Signal{
			evidence(
				"did:plc:one",
				"This is not a meme.",
			),
			evidence(
				"did:plc:two",
				"Definitely not a meme.",
			),
		},
	)

	if got.Primary != Internet {
		t.Fatal(
			"negated cue manufactured classification",
		)
	}
}

func TestWikipediaIsContextOnly(t *testing.T) {
	got := Classify(
		"Vlogmas",
		[]model.Signal{
			{
				ID: "wikipedia:vlogmas",

				Source: model.Source{
					Name:   "Wikipedia",
					Domain: "wikipedia.org",
				},

				DiscoveryChannel: "wikipedia",
				Title:            "Vlogmas",
			},
		},
	)

	if got.Primary != Internet {
		t.Fatal(
			"Wikipedia alone manufactured cultural classification",
		)
	}
}

func TestClusteringTextExcludesMetadata(t *testing.T) {
	signal := evidence(
		"did:plc:one",
		"Related article about a viral meme.",
	)

	signal.Title = "Database update"
	signal.ClusterText = "Database update"

	got := Classify(
		"Database update",
		[]model.Signal{signal},
	)

	if got.Primary != Internet {
		t.Fatal(
			"unrelated metadata contaminated classification",
		)
	}
}

func TestSeasonalPrecedence(t *testing.T) {
	got := Classify(
		"Vlogmas creator challenge",
		[]model.Signal{
			evidence(
				"did:plc:one",
				"Vlogmas creator challenge begins.",
			),
		},
	)

	if got.Primary != Seasonal {
		t.Fatalf(
			"primary=%s, want seasonal",
			got.Primary,
		)
	}

	if len(got.Secondary) != 1 ||
		got.Secondary[0] != Participatory {
		t.Fatalf(
			"secondary=%+v",
			got.Secondary,
		)
	}
}

func TestEvidenceBudget(t *testing.T) {
	values := make(
		[]model.Signal,
		0,
		1000,
	)

	for i := 0; i < 1000; i++ {
		values = append(
			values,
			evidence(
				fmt.Sprintf(
					"did:plc:%d",
					i,
				),
				"Vlogmas continues.",
			),
		)
	}

	got := Classify(
		"Vlogmas",
		values,
	)

	if got.Supporting > MaxEvidence {
		t.Fatal(
			"evidence budget exceeded",
		)
	}
}

func TestTextBudget(t *testing.T) {
	text := strings.Repeat(
		"ordinary discussion ",
		1000,
	) + " viral meme"

	got := Classify(
		"Discussion",
		[]model.Signal{
			evidence("did:plc:one", text),
			evidence("did:plc:two", text),
		},
	)

	if got.Primary != Internet {
		t.Fatal(
			"classifier read beyond input budget",
		)
	}
}
