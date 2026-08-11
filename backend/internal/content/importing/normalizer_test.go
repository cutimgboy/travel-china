package importing_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/tests/fixtures"
)

func TestParserMarksInvalidCandidateValuesWithoutDroppingRawEvidence(t *testing.T) {
	workbook := fixtures.POIWorkbook(fixtures.WorkbookOptions{InvalidPrice: true, InvalidDate: true, InvalidAddress: true, InvalidOpening: true})
	parsed, err := importing.NewWorkbookParser().Parse(context.Background(), bytes.NewReader(workbook), int64(len(workbook)), parserOptions(importing.SchemaVersionV1))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	first := parsed.Records[0]
	for _, code := range []importing.QualityCode{
		importing.QualityInvalidPrice,
		importing.QualityInvalidCollectedAt,
		importing.QualityBuildingOnlyAddress,
		importing.QualityInvalidOpeningHours,
		importing.QualityInvalidPhone,
	} {
		if !first.HasQualityCode(code) {
			t.Errorf("missing quality code %s", code)
		}
	}
	if first.Raw.Price == "" || first.Raw.CollectedAt == "" || first.Raw.Address == "" || first.Raw.OpeningHours == "" {
		t.Fatal("invalid candidate values must retain raw evidence")
	}
	if first.Candidate.AveragePriceCNY != nil || first.Candidate.CollectedAt != nil || len(first.Candidate.OpeningPeriods) != 0 {
		t.Fatal("invalid values must not become canonical candidates")
	}
}

func TestParserNormalizesChinaLandlineForPOICandidateMatching(t *testing.T) {
	workbook := fixtures.POIWorkbook(fixtures.WorkbookOptions{})
	parsed, err := importing.NewWorkbookParser().Parse(context.Background(), bytes.NewReader(workbook), int64(len(workbook)), parserOptions(importing.SchemaVersionV1))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	phone := parsed.Records[1].Candidate.Phone
	if phone == nil || *phone != "+8675512345678" {
		t.Fatalf("normalized Shenzhen landline = %v, want +8675512345678", phone)
	}
}
