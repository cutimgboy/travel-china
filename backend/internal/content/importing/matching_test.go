package importing

import (
	"context"
	"testing"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

// This catches a unique exact city/name candidate with corroborating phone and
// address being ranked below weaker candidates or losing its explanatory codes.
func TestMatchRanksUniqueExactNamePhoneAndAddressAsHighConfidence(t *testing.T) {
	phone := "+8675512345678"
	record := reviewedRecord()
	record.Canonical.Phone = &phone
	targetID := uuid.MustParse("82000000-0000-5000-8000-000000000001")
	target := &recordingImportTarget{candidates: []poi.CandidateSummary{{ID: targetID, CityID: record.Canonical.CityID, NormalizedName: record.Canonical.NormalizedName, Phone: &phone, Address: record.Canonical.Address}}}

	matches, err := GenerateMatches(context.Background(), target, record, "matcher-v1")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 || matches[0].POIID != targetID || !matches[0].HighConfidence || matches[0].Score != 1 {
		t.Fatalf("matches = %#v", matches)
	}
	assertReasonCodes(t, matches[0].ReasonCodes, ReasonNameExact, ReasonPhoneExact, ReasonAddressExact)
}

// This catches name-only equality being treated as identity and auto-linking a
// record without the mandatory human confirmation.
func TestMatchNameOnlyStillRequiresHumanConfirmation(t *testing.T) {
	record := reviewedRecord()
	target := &recordingImportTarget{candidates: []poi.CandidateSummary{{ID: uuid.New(), CityID: record.Canonical.CityID, NormalizedName: record.Canonical.NormalizedName}}}

	matches, err := GenerateMatches(context.Background(), target, record, "matcher-v1")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 || matches[0].HighConfidence || matches[0].Score != 0.6 {
		t.Fatalf("name-only matches = %#v", matches)
	}
	assertReasonCodes(t, matches[0].ReasonCodes, ReasonNameExact)
}

// This catches same-name branches inheriting database order instead of the
// deterministic evidence score, rank, then POI-ID order reviewers rely on.
func TestMatchSameNameCandidatesAreDeterministicallyOrdered(t *testing.T) {
	phone := "+8675512345678"
	record := reviewedRecord()
	record.Canonical.Phone = &phone
	weaker := uuid.MustParse("82000000-0000-5000-8000-000000000003")
	stronger := uuid.MustParse("82000000-0000-5000-8000-000000000002")
	target := &recordingImportTarget{candidates: []poi.CandidateSummary{
		{ID: weaker, CityID: record.Canonical.CityID, NormalizedName: record.Canonical.NormalizedName},
		{ID: stronger, CityID: record.Canonical.CityID, NormalizedName: record.Canonical.NormalizedName, Phone: &phone},
	}}

	matches, err := GenerateMatches(context.Background(), target, record, "matcher-v1")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 2 || matches[0].POIID != stronger || matches[0].Rank != 1 || matches[1].POIID != weaker || matches[1].Rank != 2 {
		t.Fatalf("ordered matches = %#v", matches)
	}
	if matches[0].HighConfidence || matches[1].HighConfidence {
		t.Fatalf("multiple same-name candidates must require human choice: %#v", matches)
	}
}

// This catches a fuzzy name plus auxiliary evidence being silently promoted to
// an accepted identity instead of remaining a review candidate.
func TestMatchFuzzyNameNeverAutoLinks(t *testing.T) {
	phone := "+8675512345678"
	record := reviewedRecord()
	record.Canonical.Phone = &phone
	target := &recordingImportTarget{candidates: []poi.CandidateSummary{{ID: uuid.New(), CityID: record.Canonical.CityID, NormalizedName: "synthetic harbour branch", Phone: &phone}}}

	matches, err := GenerateMatches(context.Background(), target, record, "matcher-v1")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 || matches[0].HighConfidence {
		t.Fatalf("fuzzy matches = %#v", matches)
	}
	for _, reason := range matches[0].ReasonCodes {
		if reason == ReasonNameExact {
			t.Fatalf("fuzzy match claimed exact name: %#v", matches[0])
		}
	}
}

func assertReasonCodes(t *testing.T, got []MatchReason, want ...MatchReason) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("reason codes = %v, want %v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("reason codes = %v, want %v", got, want)
		}
	}
}
