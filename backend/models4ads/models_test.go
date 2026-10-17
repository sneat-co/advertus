package models4ads

import (
	"testing"
	"time"

	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/advertus/backend/const4ads"
	"github.com/strongo/strongoapp/with"
)

func TestIsKnownAdStatus(t *testing.T) {
	statuses := []AdStatus{
		AdStatusDraft,
		AdStatusInReview,
		AdStatusApproved,
		AdStatusRejected,
		AdStatusActive,
		AdStatusPaused,
		AdStatusCanceled,
	}
	for _, st := range statuses {
		if !IsKnownAdStatus(st) {
			t.Errorf("expected IsKnownAdStatus(%q) to be true", st)
		}
	}
	if IsKnownAdStatus("unknown") {
		t.Error("expected IsKnownAdStatus('unknown') to be false")
	}
}

func TestIsKnownAdType(t *testing.T) {
	if !IsKnownAdType(AdTypeTargeted) {
		t.Error("expected IsKnownAdType(AdTypeTargeted) to be true")
	}
	if !IsKnownAdType(AdTypeTailored) {
		t.Error("expected IsKnownAdType(AdTypeTailored) to be true")
	}
	if IsKnownAdType("unknown") {
		t.Error("expected IsKnownAdType('unknown') to be false")
	}
}

func validAdBrief() AdBrief {
	now := time.Now()
	return AdBrief{
		CreatedFields: with.CreatedFields{
			CreatedAtField: with.CreatedAtField{CreatedAt: now},
			CreatedByField: with.CreatedByField{CreatedBy: "user1"},
		},
		Status:        AdStatusDraft,
		Activities:    []string{"act1"},
		Text:          "Some ad text",
		Currency:      "USD",
		MaxCPM:        100,
		MaxBidsPerDay: []int{10, 5, 1},
	}
}

func TestAdBrief_Validate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		b := validAdBrief()
		if err := b.Validate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("missing_status", func(t *testing.T) {
		b := validAdBrief()
		b.Status = ""
		if err := b.Validate(); err == nil {
			t.Fatal("expected error for empty status")
		}
	})

	t.Run("unknown_status", func(t *testing.T) {
		b := validAdBrief()
		b.Status = "invalid"
		if err := b.Validate(); err == nil {
			t.Fatal("expected error for unknown status")
		}
	})

	t.Run("empty_activities", func(t *testing.T) {
		b := validAdBrief()
		b.Activities = nil
		if err := b.Validate(); err == nil {
			t.Fatal("expected error for empty activities")
		}
	})

	t.Run("missing_currency", func(t *testing.T) {
		b := validAdBrief()
		b.Currency = ""
		if err := b.Validate(); err == nil {
			t.Fatal("expected error for empty currency")
		}
	})

	t.Run("missing_text", func(t *testing.T) {
		b := validAdBrief()
		b.Text = ""
		if err := b.Validate(); err == nil {
			t.Fatal("expected error for empty text")
		}
	})

	t.Run("negative_max_cpm", func(t *testing.T) {
		b := validAdBrief()
		b.MaxCPM = -1
		if err := b.Validate(); err == nil {
			t.Fatal("expected error for negative maxCPM")
		}
	})

	t.Run("max_bids_non_decreasing", func(t *testing.T) {
		b := validAdBrief()
		b.MaxBidsPerDay = []int{5, 5}
		if err := b.Validate(); err == nil {
			t.Fatal("expected error for non-decreasing bids")
		}

		b.MaxBidsPerDay = []int{5, 10}
		if err := b.Validate(); err == nil {
			t.Fatal("expected error for increasing bids")
		}

		b.MaxBidsPerDay = []int{0}
		if err := b.Validate(); err == nil {
			t.Fatal("expected error for non-positive bid")
		}
	})

	t.Run("created_fields_invalid", func(t *testing.T) {
		b := validAdBrief()
		b.CreatedAt = time.Time{}
		if err := b.Validate(); err == nil {
			t.Fatal("expected error for zero CreatedAt")
		}
	})
}

func validAdBaseDbo() AdBaseDbo {
	return AdBaseDbo{
		AdBrief:     validAdBrief(),
		Lang:        "en",
		Country:     "US",
		SubmittedAt: time.Time{}, // Draft allows zero SubmittedAt
	}
}

func TestAdBaseDbo_Validate(t *testing.T) {
	t.Run("valid_draft", func(t *testing.T) {
		dbo := validAdBaseDbo()
		if err := dbo.Validate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("non_draft_missing_submitted_at", func(t *testing.T) {
		dbo := validAdBaseDbo()
		dbo.Status = AdStatusInReview
		dbo.SubmittedAt = time.Time{}
		if err := dbo.Validate(); err == nil {
			t.Fatal("expected error for missing submittedAt in non-draft")
		}
	})

	t.Run("non_draft_with_submitted_at", func(t *testing.T) {
		dbo := validAdBaseDbo()
		dbo.Status = AdStatusInReview
		dbo.SubmittedAt = time.Now()
		if err := dbo.Validate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("missing_lang", func(t *testing.T) {
		dbo := validAdBaseDbo()
		dbo.Lang = ""
		if err := dbo.Validate(); err == nil {
			t.Fatal("expected error for missing lang")
		}
	})

	t.Run("wildcard_lang", func(t *testing.T) {
		dbo := validAdBaseDbo()
		dbo.Lang = "*"
		if err := dbo.Validate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("invalid_lang_length", func(t *testing.T) {
		dbo := validAdBaseDbo()
		dbo.Lang = "eng"
		if err := dbo.Validate(); err == nil {
			t.Fatal("expected error for 3-letter lang")
		}
		dbo.Lang = "e"
		if err := dbo.Validate(); err == nil {
			t.Fatal("expected error for 1-letter lang")
		}
	})

	t.Run("missing_country", func(t *testing.T) {
		dbo := validAdBaseDbo()
		dbo.Country = ""
		if err := dbo.Validate(); err == nil {
			t.Fatal("expected error for missing country")
		}
	})
}

func validAdDbo() AdDbo {
	return AdDbo{
		AdBaseDbo: validAdBaseDbo(),
		Type:      AdTypeTargeted,
		Status:    AdStatusDraft,
		Country:   "US",
	}
}

func TestAdDbo_Validate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		dbo := validAdDbo()
		if err := dbo.Validate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("invalid_type", func(t *testing.T) {
		dbo := validAdDbo()
		dbo.Type = "unknown_type"
		if err := dbo.Validate(); err == nil {
			t.Fatal("expected error for invalid type")
		}
	})

	t.Run("invalid_status", func(t *testing.T) {
		dbo := validAdDbo()
		dbo.Status = "unknown_status"
		if err := dbo.Validate(); err == nil {
			t.Fatal("expected error for invalid status")
		}
	})

	t.Run("missing_country", func(t *testing.T) {
		dbo := validAdDbo()
		dbo.Country = ""
		if err := dbo.Validate(); err == nil {
			t.Fatal("expected error for missing country")
		}
	})
}

func TestAdEntryConstructors(t *testing.T) {
	key := NewAdvertusExtKey()
	if key == nil || key.ID != const4ads.ExtensionID {
		t.Fatalf("unexpected key: %v", key)
	}

	t.Run("NewAdEntry_with_nil_dbo", func(t *testing.T) {
		entry := NewAdEntry("ad123", nil)
		if entry.ID != "ad123" {
			t.Fatalf("expected ID ad123, got %s", entry.ID)
		}
		if entry.Data == nil {
			t.Fatal("expected non-nil Data")
		}
	})

	t.Run("NewAdEntry_with_dbo", func(t *testing.T) {
		dbo := validAdDbo()
		entry := NewAdEntry("ad123", &dbo)
		if entry.ID != "ad123" {
			t.Fatalf("expected ID ad123, got %s", entry.ID)
		}
		if entry.Data.Country != "US" {
			t.Fatalf("expected country US, got %s", entry.Data.Country)
		}
	})

	t.Run("NewAdEntryWithIncompleteKey_with_nil_dbo", func(t *testing.T) {
		entry := NewAdEntryWithIncompleteKey(key, nil)
		if entry.ID != "" {
			t.Fatalf("expected empty ID, got %s", entry.ID)
		}
		if entry.Data == nil {
			t.Fatal("expected non-nil Data")
		}
	})

	t.Run("NewAdEntryWithIncompleteKey_with_dbo", func(t *testing.T) {
		dbo := validAdDbo()
		entry := NewAdEntryWithIncompleteKey(key, &dbo)
		if entry.ID != "" {
			t.Fatalf("expected empty ID, got %s", entry.ID)
		}
		if entry.Data.Country != "US" {
			t.Fatalf("expected country US, got %s", entry.Data.Country)
		}
	})
}

func validAdDraftDbo() AdDraftDbo {
	return AdDraftDbo{
		AdBaseDbo: validAdBaseDbo(),
		AdID:      "",
	}
}

func TestAdDraftDbo_Validate(t *testing.T) {
	t.Run("valid_draft", func(t *testing.T) {
		dbo := validAdDraftDbo()
		if err := dbo.Validate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("base_validation_error", func(t *testing.T) {
		dbo := validAdDraftDbo()
		dbo.Country = ""
		if err := dbo.Validate(); err == nil {
			t.Fatal("expected error from base validation")
		}
	})

	t.Run("in_review_missing_ad_id", func(t *testing.T) {
		dbo := validAdDraftDbo()
		dbo.Status = AdStatusInReview
		dbo.SubmittedAt = time.Now()
		dbo.AdID = ""
		if err := dbo.Validate(); err == nil {
			t.Fatal("expected error for missing adID when in review")
		}
	})

	t.Run("in_review_with_ad_id", func(t *testing.T) {
		dbo := validAdDraftDbo()
		dbo.Status = AdStatusInReview
		dbo.SubmittedAt = time.Now()
		dbo.AdID = "ad123"
		if err := dbo.Validate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("unexpected_status", func(t *testing.T) {
		dbo := validAdDraftDbo()
		dbo.Status = AdStatusApproved
		dbo.SubmittedAt = time.Now()
		if err := dbo.Validate(); err == nil {
			t.Fatal("expected error for unexpected status in draft")
		}
	})
}

func TestAdDraftEntryConstructors(t *testing.T) {
	parent := NewAdvertusExtKey()

	t.Run("NewAdDraftEntry_with_nil_dbo", func(t *testing.T) {
		entry := NewAdDraftEntry(parent, nil)
		if entry.ID != "" {
			t.Fatalf("expected empty ID, got %s", entry.ID)
		}
		if entry.Data == nil {
			t.Fatal("expected non-nil Data")
		}
	})

	t.Run("NewAdDraftEntry_with_dbo", func(t *testing.T) {
		dbo := validAdDraftDbo()
		entry := NewAdDraftEntry(parent, &dbo)
		if entry.ID != "" {
			t.Fatalf("expected empty ID, got %s", entry.ID)
		}
		if entry.Data.Country != "US" {
			t.Fatalf("expected country US, got %s", entry.Data.Country)
		}
	})

	t.Run("NewAdEntryFromDraft_empty_AdID", func(t *testing.T) {
		dbo := validAdDraftDbo()
		draft := dalrecord.NewDataWithID("draft1", dalrecord.NewKeyWithParentAndID(parent, "drafts", "draft1"), &dbo)
		ad := NewAdEntryFromDraft(draft, "target_audience")
		if ad.Key.ID != nil {
			t.Fatalf("expected incomplete key, got ID %v", ad.Key.ID)
		}
		if ad.Data.Target != "target_audience" {
			t.Fatalf("expected target_audience, got %s", ad.Data.Target)
		}
	})

	t.Run("NewAdEntryFromDraft_with_AdID", func(t *testing.T) {
		dbo := validAdDraftDbo()
		dbo.AdID = "existing_ad_123"
		draft := dalrecord.NewDataWithID("draft1", dalrecord.NewKeyWithParentAndID(parent, "drafts", "draft1"), &dbo)
		ad := NewAdEntryFromDraft(draft, "target_audience")
		if ad.ID != "existing_ad_123" {
			t.Fatalf("expected existing_ad_123, got %s", ad.ID)
		}
		if ad.Data.Target != "target_audience" {
			t.Fatalf("expected target_audience, got %s", ad.Data.Target)
		}
	})
}
