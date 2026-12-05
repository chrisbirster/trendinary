package recent

import (
	"github.com/chrisbirster/trendinary/internal/model"
	"testing"
	"time"
)

func TestExpiryHeapMemoryBudget(t *testing.T) {
	s := New(10, time.Hour)
	now := time.Now()
	s.Upsert(model.Signal{ID: "old"}, now.Add(-time.Minute))
	for i := 0; i < 1000; i++ {
		s.Upsert(model.Signal{ID: "updated"}, now.Add(time.Duration(i)*time.Millisecond))
	}
	if len(s.expiry) > 2*s.maxEntries {
		t.Fatalf("heap grew to %d", len(s.expiry))
	}
	got := s.RecentLimit(time.Time{}, 1)
	if len(got) != 1 || got[0].ID != "updated" {
		t.Fatalf("unexpected recent: %+v", got)
	}
}
