package importing

import (
	"context"
	"sort"
	"strings"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

type MatchReason string

const (
	ReasonNameExact       MatchReason = "NAME_EXACT"
	ReasonPhoneExact      MatchReason = "PHONE_EXACT"
	ReasonAddressExact    MatchReason = "ADDRESS_EXACT"
	ReasonCoordinateNear  MatchReason = "COORDINATE_NEAR"
	ReasonManualSelection MatchReason = "MANUAL_SELECTION"
)

type Match struct {
	POIID          uuid.UUID
	MatcherVersion string
	Score          float64
	ReasonCodes    []MatchReason
	Rank           int
	HighConfidence bool
}

func GenerateMatches(ctx context.Context, target poi.ImportTarget, record Record, version string) ([]Match, error) {
	candidates, err := target.FindCandidates(ctx, poi.CandidateQuery{CityID: record.Canonical.CityID, NormalizedName: record.Canonical.NormalizedName, Phone: record.Canonical.Phone, Address: record.Canonical.Address, Location: record.Canonical.Location, Limit: 20})
	if err != nil {
		return nil, err
	}
	matches := make([]Match, 0, len(candidates))
	for _, candidate := range candidates {
		reasons := make([]MatchReason, 0, 3)
		score := 0.0
		nameExact := candidate.CityID == record.Canonical.CityID && candidate.NormalizedName == record.Canonical.NormalizedName
		if nameExact {
			reasons = append(reasons, ReasonNameExact)
			score += .6
		}
		if record.Canonical.Phone != nil && candidate.Phone != nil && *record.Canonical.Phone == *candidate.Phone {
			reasons = append(reasons, ReasonPhoneExact)
			score += .25
		}
		if record.Canonical.Address != "" && strings.EqualFold(cleanText(candidate.Address), cleanText(record.Canonical.Address)) {
			reasons = append(reasons, ReasonAddressExact)
			score += .15
		}
		if score == 0 {
			continue
		}
		matches = append(matches, Match{POIID: candidate.ID, MatcherVersion: version, Score: score, ReasonCodes: reasons})
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Score != matches[j].Score {
			return matches[i].Score > matches[j].Score
		}
		return matches[i].POIID.String() < matches[j].POIID.String()
	})
	for i := range matches {
		matches[i].Rank = i + 1
		matches[i].HighConfidence = len(matches) == 1 && matches[i].Score == 1
	}
	return matches, nil
}
