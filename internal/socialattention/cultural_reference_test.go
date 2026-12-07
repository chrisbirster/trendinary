package socialattention

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

// These strings are synthetic textual exercises derived from owner-supplied
// ground-truth topic labels, not captured posts or historical observations.
func TestM4GroundTruthReferences(t *testing.T) {
	for _,tc:=range []struct{input,want string}{
		{"#IceBucketChallenge","ice bucket challenge"},
		{"#DalgonaCoffee","dalgona coffee"},
		{"People call it “OK Boomer”","ok boomer"},
		{"Trying the Harlem Shake meme","harlem shake meme"},
		{"Trying the In My Feelings challenge","feelings challenge"},
		{"Sharing “Spotify Wrapped” this year","spotify wrapped"},
		{"#PumpkinSpiceLatte","pumpkin spice latte"},
		{"Playing “Pokémon Go”","pokémon go"},
		{"#DistractedBoyfriend","distracted boyfriend"},
	}{
		got:=Extract(tc.input)
		if !contains(got.Phrases,tc.want){t.Errorf("%q missing %q: %+v",tc.input,tc.want,got)}
	}
}
func TestM4GenericAndBoundaries(t *testing.T){
	for _,input:=range []string{"viral trending video share follow","great amazing awesome video","https://example.org/path#FakeTag"}{
		got:=Extract(input)
		if len(got.Phrases)!=0||len(got.Hashtags)!=0{t.Errorf("generic or URL fragment: %+v",got)}
	}
	got:=Extract("Pumpkin spice. Coffee beans")
	if contains(got.Phrases,"spice coffee")||contains(got.Phrases,"pumpkin spice coffee"){t.Fatal("cross-sentence phrase")}
	got=Extract("Pumpkin spice https://example.org/a coffee beans")
	if contains(got.Phrases,"spice coffee"){t.Fatal("cross-link phrase")}
}
func TestM4DeterminismAndBounds(t *testing.T){
	input:=strings.Repeat("#IceBucketChallenge “Pokémon Go” dance challenge. ",1000)
	a,b:=Extract(input),Extract(input)
	if !reflect.DeepEqual(a,b)||len(a.Phrases)>MaxPhrases||len(a.Hashtags)>MaxHashtags||len(a.Links)>MaxLinks{t.Fatal("unstable or unbounded")}
	for _,key:=range a.Keys(){if len(key.Value)>MaxKeyBytes||!utf8.ValidString(key.Value){t.Fatal("invalid key")}}
}
