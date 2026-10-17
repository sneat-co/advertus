package moderation

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sneat-co/advertus/backend/models4ads"
)

type memoryStore struct {
	ad      models4ads.AdEntry
	loadErr error
	saveErr error
	saves   int
}

func (s *memoryStore) Load(context.Context, string) (models4ads.AdEntry, error) {
	if s.loadErr != nil {
		return models4ads.AdEntry{}, s.loadErr
	}
	return s.ad, nil
}

func (s *memoryStore) SaveModeration(_ context.Context, ad models4ads.AdEntry) error {
	if s.saveErr != nil {
		return s.saveErr
	}
	s.ad = ad
	s.saves++
	return nil
}

func TestModerateUsesApplicationPort(t *testing.T) {
	ctx := context.Background()

	t.Run("missing_ad_or_moderator_id", func(t *testing.T) {
		s := Service{Store: &memoryStore{}}
		if err := s.Moderate(ctx, Command{AdID: "", ModeratorID: "mod", Decision: Approve}); err == nil {
			t.Fatal("expected error for empty AdID")
		}
		if err := s.Moderate(ctx, Command{AdID: "ad", ModeratorID: "", Decision: Approve}); err == nil {
			t.Fatal("expected error for empty ModeratorID")
		}
	})

	t.Run("unsupported_decision", func(t *testing.T) {
		s := Service{Store: &memoryStore{}}
		if err := s.Moderate(ctx, Command{AdID: "ad", ModeratorID: "mod", Decision: "unknown"}); err == nil {
			t.Fatal("expected error for unsupported decision")
		}
	})

	t.Run("store_load_error", func(t *testing.T) {
		s := Service{
			Store: &memoryStore{loadErr: errors.New("load_failed")},
		}
		if err := s.Moderate(ctx, Command{AdID: "ad", ModeratorID: "mod", Decision: Approve}); err == nil {
			t.Fatal("expected error on store load failure")
		}
	})

	t.Run("already_approved_returns_nil", func(t *testing.T) {
		store := &memoryStore{ad: models4ads.NewAdEntry("ad", &models4ads.AdDbo{Status: models4ads.AdStatusApproved})}
		s := Service{Store: store}
		if err := s.Moderate(ctx, Command{AdID: "ad", ModeratorID: "mod", Decision: Approve}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if store.saves != 0 {
			t.Fatal("expected no save when already approved")
		}
	})

	t.Run("not_in_review_error", func(t *testing.T) {
		store := &memoryStore{ad: models4ads.NewAdEntry("ad", &models4ads.AdDbo{Status: models4ads.AdStatusDraft})}
		s := Service{Store: store}
		if err := s.Moderate(ctx, Command{AdID: "ad", ModeratorID: "mod", Decision: Approve}); err == nil {
			t.Fatal("expected error for draft status")
		}
	})

	t.Run("approve_with_custom_now", func(t *testing.T) {
		store := &memoryStore{ad: models4ads.NewAdEntry("ad", &models4ads.AdDbo{Status: models4ads.AdStatusInReview})}
		now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		s := Service{Store: store, Now: func() time.Time { return now }}
		err := s.Moderate(ctx, Command{AdID: "ad", ModeratorID: "mod", Decision: Approve})
		if err != nil {
			t.Fatal(err)
		}
		if store.saves != 1 || store.ad.Data.Status != models4ads.AdStatusApproved || !store.ad.Data.ModeratedAt.Equal(now) || store.ad.Data.ModeratedBy != "mod" {
			t.Fatal("moderation did not persist expected envelope")
		}
	})

	t.Run("reject_with_default_now", func(t *testing.T) {
		store := &memoryStore{ad: models4ads.NewAdEntry("ad", &models4ads.AdDbo{Status: models4ads.AdStatusInReview})}
		s := Service{Store: store}
		before := time.Now().Add(-time.Second)
		err := s.Moderate(ctx, Command{AdID: "ad", ModeratorID: "mod", Decision: Reject})
		if err != nil {
			t.Fatal(err)
		}
		if store.saves != 1 || store.ad.Data.Status != models4ads.AdStatusRejected || store.ad.Data.ModeratedAt.Before(before) || store.ad.Data.ModeratedBy != "mod" {
			t.Fatal("moderation did not persist expected rejection envelope")
		}
	})

	t.Run("store_save_error", func(t *testing.T) {
		store := &memoryStore{
			ad:      models4ads.NewAdEntry("ad", &models4ads.AdDbo{Status: models4ads.AdStatusInReview}),
			saveErr: errors.New("save_failed"),
		}
		s := Service{Store: store}
		if err := s.Moderate(ctx, Command{AdID: "ad", ModeratorID: "mod", Decision: Approve}); err == nil {
			t.Fatal("expected error on store save failure")
		}
	})
}
