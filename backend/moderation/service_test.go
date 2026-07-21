package moderation

import (
	"context"
	"github.com/sneat-co/advertus/backend/models4ads"
	"testing"
	"time"
)

type memoryStore struct {
	ad    models4ads.AdEntry
	saves int
}

func (s *memoryStore) Load(context.Context, string) (models4ads.AdEntry, error) { return s.ad, nil }
func (s *memoryStore) SaveModeration(_ context.Context, ad models4ads.AdEntry) error {
	s.ad = ad
	s.saves++
	return nil
}
func TestModerateUsesApplicationPort(t *testing.T) {
	s := &memoryStore{ad: models4ads.NewAdEntry("ad", &models4ads.AdDbo{Status: models4ads.AdStatusInReview})}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	err := (Service{Store: s, Now: func() time.Time { return now }}).Moderate(context.Background(), Command{AdID: "ad", ModeratorID: "mod", Decision: Approve})
	if err != nil {
		t.Fatal(err)
	}
	if s.saves != 1 || s.ad.Data.Status != models4ads.AdStatusApproved || !s.ad.Data.ModeratedAt.Equal(now) {
		t.Fatal("moderation did not persist expected envelope")
	}
}
