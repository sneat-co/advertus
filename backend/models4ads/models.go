package models4ads

import (
	"fmt"
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/advertus/backend/const4ads"
	"github.com/strongo/strongoapp/with"
	"github.com/strongo/validation"
	"math"
	"reflect"
	"time"
)

const AdsCollectionName = "ads"

type AdStatus string

const (
	AdStatusDraft    AdStatus = "draft"
	AdStatusInReview AdStatus = "in_review"
	AdStatusApproved AdStatus = "approved"
	AdStatusRejected AdStatus = "rejected"
	AdStatusActive   AdStatus = "active"
	AdStatusPaused   AdStatus = "paused"
	AdStatusCanceled AdStatus = "canceled"
)

func IsKnownAdStatus(v AdStatus) bool {
	switch v {
	case AdStatusDraft, AdStatusInReview, AdStatusApproved, AdStatusRejected, AdStatusActive, AdStatusPaused, AdStatusCanceled:
		return true
	}
	return false
}

type AdType string

const (
	AdTypeTargeted AdType = "targeted"
	AdTypeTailored AdType = "tailored"
)

func IsKnownAdType(v AdType) bool { return v == AdTypeTargeted || v == AdTypeTailored }

type AdBrief struct {
	with.CreatedFields
	Status        AdStatus `json:"status" firestore:"status"`
	Activities    []string `json:"activities" firestore:"activities"`
	Text          string   `json:"text" firestore:"text"`
	Currency      string   `json:"currency" firestore:"currency"`
	MaxBidsPerDay []int    `json:"maxBidsPerDay" firestore:"maxBidsPerDay"`
	MaxCPM        int      `json:"maxCPM,omitempty" firestore:"maxCPM,omitempty"`
}

func (v AdBrief) Validate() error {
	if v.Status == "" {
		return validation.NewErrRecordIsMissingRequiredField("status")
	}
	if !IsKnownAdStatus(v.Status) {
		return validation.NewErrBadRecordFieldValue("status", "unknown status")
	}
	if len(v.Activities) == 0 {
		return validation.NewErrRecordIsMissingRequiredField("activities")
	}
	if v.Currency == "" || v.Text == "" {
		return validation.NewErrRecordIsMissingRequiredField("brief")
	}
	if v.MaxCPM < 0 {
		return validation.NewErrBadRecordFieldValue("maxCPM", fmt.Sprint(v.MaxCPM))
	}
	previous := math.MaxInt
	for _, bid := range v.MaxBidsPerDay {
		if bid <= 0 || bid >= previous {
			return validation.NewErrBadRecordFieldValue("maxBidsPerDay", "must strictly decrease")
		}
		previous = bid
	}
	return v.CreatedFields.Validate()
}

type AdBaseDbo struct {
	AdBrief
	Lang        string    `json:"lang" firestore:"lang"`
	Country     string    `json:"country" firestore:"country"`
	SubmittedAt time.Time `json:"submittedAt,omitempty" firestore:"submittedAt,omitempty"`
}

func (v AdBaseDbo) Validate() error {
	if v.Status != AdStatusDraft && v.SubmittedAt.IsZero() {
		return validation.NewErrRecordIsMissingRequiredField("submittedAt")
	}
	if v.Lang == "" {
		return validation.NewErrRecordIsMissingRequiredField("lang")
	}
	if v.Lang != "*" && len(v.Lang) != 2 {
		return validation.NewErrBadRecordFieldValue("lang", "must be two letters")
	}
	if v.Country == "" {
		return validation.NewErrRecordIsMissingRequiredField("country")
	}
	return v.AdBrief.Validate()
}

type AdDbo struct {
	AdBaseDbo
	Type        AdType    `json:"type" firestore:"type"`
	IsPaused    bool      `json:"isPaused" firestore:"isPaused"`
	Target      string    `json:"target,omitempty" firestore:"target,omitempty"`
	Country     string    `json:"country" firestore:"country"`
	Status      AdStatus  `json:"status" firestore:"status"`
	SubmittedAt time.Time `json:"submittedAt,omitempty" firestore:"submittedAt,omitempty"`
	ModeratedAt time.Time `json:"moderatedAt,omitempty" firestore:"moderatedAt,omitempty"`
	ModeratedBy string    `json:"moderatedBy,omitempty" firestore:"moderatedBy,omitempty"`
}

func (v AdDbo) Validate() error {
	if !IsKnownAdType(v.Type) {
		return validation.NewErrBadRecordFieldValue("type", "unsupported")
	}
	if !IsKnownAdStatus(v.Status) {
		return validation.NewErrBadRecordFieldValue("status", "unsupported")
	}
	if v.Country == "" {
		return validation.NewErrRecordIsMissingRequiredField("country")
	}
	return v.AdBaseDbo.Validate()
}

type AdEntry = dalrecord.DataWithID[string, *AdDbo]

func NewAdvertusExtKey() *dalrecord.Key { return dalrecord.NewKeyWithID("ext", const4ads.ExtensionID) }
func NewAdEntry(id string, dbo *AdDbo) AdEntry {
	if dbo == nil {
		dbo = new(AdDbo)
	}
	return dalrecord.NewDataWithID(id, dalrecord.NewKeyWithParentAndID(NewAdvertusExtKey(), AdsCollectionName, id), dbo)
}
func NewAdEntryWithIncompleteKey(parent *dalrecord.Key, dbo *AdDbo) AdEntry {
	if dbo == nil {
		dbo = new(AdDbo)
	}
	return dalrecord.NewDataWithID("", dalrecord.NewIncompleteKey(AdsCollectionName, reflect.String, parent), dbo)
}

type AdDraftDbo struct {
	AdBaseDbo
	AdID string `json:"adID,omitempty" firestore:"adID,omitempty"`
}

func (v AdDraftDbo) Validate() error {
	if err := v.AdBaseDbo.Validate(); err != nil {
		return err
	}
	if v.Status == AdStatusInReview && v.AdID == "" {
		return validation.NewErrRecordIsMissingRequiredField("adID")
	}
	if v.Status != AdStatusDraft && v.Status != AdStatusInReview {
		return validation.NewErrBadRecordFieldValue("status", "unexpected")
	}
	return nil
}

type AdDraftEntry = dalrecord.DataWithID[string, *AdDraftDbo]

func NewAdDraftEntry(parent *dalrecord.Key, dbo *AdDraftDbo) AdDraftEntry {
	if dbo == nil {
		dbo = new(AdDraftDbo)
	}
	return dalrecord.NewDataWithID("", dalrecord.NewIncompleteKey(AdsCollectionName, reflect.String, parent), dbo)
}
func NewAdEntryFromDraft(draft AdDraftEntry, target string) AdEntry {
	dbo := &AdDbo{AdBaseDbo: draft.Data.AdBaseDbo, Status: draft.Data.Status, Country: draft.Data.Country, SubmittedAt: draft.Data.SubmittedAt, Target: target}
	if draft.Data.AdID == "" {
		return NewAdEntryWithIncompleteKey(draft.Key.Parent(), dbo)
	}
	return NewAdEntry(draft.Data.AdID, dbo)
}
