// Package moderation exposes the application port used by bot delivery.
package moderation

import (
	"context"
	"fmt"
	"github.com/sneat-co/advertus/backend/models4ads"
	"time"
)

type Decision string

const (
	Approve Decision = "approved"
	Reject  Decision = "rejected"
)

type Command struct {
	AdID        string
	ModeratorID string
	Decision    Decision
}

// Store is consumer-owned: no DALgo DB, session, or transaction crosses this port.
type Store interface {
	Load(context.Context, string) (models4ads.AdEntry, error)
	SaveModeration(context.Context, models4ads.AdEntry) error
}
type Service struct {
	Store Store
	Now   func() time.Time
}

func (s Service) Moderate(ctx context.Context, c Command) error {
	if c.AdID == "" || c.ModeratorID == "" {
		return fmt.Errorf("ad and moderator IDs are required")
	}
	if c.Decision != Approve && c.Decision != Reject {
		return fmt.Errorf("unsupported moderation decision %q", c.Decision)
	}
	ad, err := s.Store.Load(ctx, c.AdID)
	if err != nil {
		return err
	}
	if ad.Data.Status == models4ads.AdStatusApproved {
		return nil
	}
	if ad.Data.Status != models4ads.AdStatusInReview {
		return fmt.Errorf("only in-review ads can be moderated, got %q", ad.Data.Status)
	}
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	if c.Decision == Approve {
		ad.Data.Status = models4ads.AdStatusApproved
	} else {
		ad.Data.Status = models4ads.AdStatusRejected
	}
	ad.Data.ModeratedBy = c.ModeratorID
	ad.Data.ModeratedAt = now()
	return s.Store.SaveModeration(ctx, ad)
}
