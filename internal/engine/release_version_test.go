package engine

import (
	"context"
	"testing"

	"github.com/chrisbirster/trendinary/internal/model"
)

func TestM5ReleaseCorroborationBothPaths(t *testing.T) {
	const at = "2026-09-03T10:00:00Z"
	for _, tc := range []struct {
		name, left, right, rightAt string
		want bool
	}{
		{"same release", "Audacity 4.0 released with redesigned interface", "Audacity launches major version 4 update", at, true},
		{"company only", "OpenAI launches coding assistant", "OpenAI office lease dispute", at, false},
		{"different version", "Audacity 4.1 released with redesigned interface", "Audacity launches major version 4 update", at, false},
		{"bare number", "Audacity 4 released with redesigned interface", "Audacity launches major version 4 update", at, false},
		{"no known time", "Audacity 4.0 released with redesigned interface", "Audacity launches major version 4 update", "", false},
		{"different product", "Audacity 4.0 released with redesigned interface", "Blender launches major version 4 update", at, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := model.Signal{ID:"a",Title:tc.left,PublishedAt:at}
			b := model.Signal{ID:"b",Title:tc.right,PublishedAt:tc.rightAt}
			if got := SameEvent(a,b,.42); got != tc.want {
				t.Fatalf("SameEvent=%v want %v",got,tc.want)
			}
			wantClusters := 2
			if tc.want { wantClusters = 1 }
			if got := ClusterSignalsV2([]model.Signal{a,b},.42); len(got)!=wantClusters {
				t.Fatalf("ordinary clusters=%d want %d",len(got),wantClusters)
			}
			got,err:=ClusterSignalsV2Context(context.Background(),[]model.Signal{a,b},.42)
			if err!=nil || len(got)!=wantClusters {
				t.Fatalf("context clusters=%d err=%v want %d",len(got),err,wantClusters)
			}
		})
	}
}

func TestM5ReleaseVersionParsing(t *testing.T) {
	for _,tc:=range []struct{text,want string}{
		{"Audacity 4.0 released","4"},
		{"Audacity launches version 4","4"},
		{"Audacity v4.1 update","4.1"},
		{"Audacity 4.0 released after 3.0",""},
		{"Audacity 4 released",""},
		{"Audacity 4.0 office dispute",""},
	} {
		if got:=releaseVersion(tc.text);got!=tc.want {t.Errorf("%q: %q want %q",tc.text,got,tc.want)}
	}
}
