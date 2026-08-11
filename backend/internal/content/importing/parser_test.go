package importing_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/tests/fixtures"
)

func TestParserParsesSyntheticV1Workbook(t *testing.T) {
	workbook := fixtures.POIWorkbook(fixtures.WorkbookOptions{})
	parsed, err := importing.NewWorkbookParser().Parse(context.Background(), bytes.NewReader(workbook), int64(len(workbook)), importing.ParserOptions{
		SchemaVersion:    importing.SchemaVersionV1,
		Timezone:         time.FixedZone("Asia/Shanghai", 8*60*60),
		MaxFileBytes:     1 << 20,
		MaxRows:          500,
		MaxUnzippedBytes: 1 << 20,
	})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got, want := len(parsed.Records), 14; got != want {
		t.Fatalf("locations = %d, want %d", got, want)
	}
	if got, want := parsed.CommentReferenceCount, 229; got != want {
		t.Fatalf("comment references = %d, want %d", got, want)
	}
	if got, want := parsed.ShopsWithComments, 13; got != want {
		t.Fatalf("shops with comments = %d, want %d", got, want)
	}

	removedRecent := 0
	missingCoordinates := 0
	missingMedia := 0
	crossMidnight := 0
	for _, record := range parsed.Records {
		if record.Raw.Name != record.Candidate.Name {
			removedRecent++
		}
		if record.Candidate.Location == nil {
			missingCoordinates++
		}
		if record.Candidate.MediaURL == nil {
			missingMedia++
		}
		if record.Candidate.PoiCategory != "restaurant" || record.Candidate.ExploreCategory != "food" || record.Candidate.ExploreSubcategory != "seafood" {
			t.Fatalf("unexpected category mapping: %#v", record.Candidate)
		}
		for _, period := range record.Candidate.OpeningPeriods {
			if period.ClosesNextDay {
				crossMidnight++
				break
			}
		}
	}
	if got, want := removedRecent, 11; got != want {
		t.Fatalf("recent-browser suffixes removed = %d, want %d", got, want)
	}
	if got, want := missingCoordinates, 14; got != want {
		t.Fatalf("missing coordinates = %d, want %d", got, want)
	}
	if got, want := missingMedia, 14; got != want {
		t.Fatalf("missing media = %d, want %d", got, want)
	}
	if got, want := crossMidnight, 9; got != want {
		t.Fatalf("cross-midnight periods = %d, want %d", got, want)
	}
	if !parsed.Records[0].HasQualityCode(importing.QualityInvalidPhone) {
		t.Fatal("synthetic abnormal phone must be a stable quality finding")
	}
}

func TestParserRejectsInvalidWorkbooks(t *testing.T) {
	valid := fixtures.POIWorkbook(fixtures.WorkbookOptions{})
	tests := []struct {
		name     string
		workbook []byte
		options  importing.ParserOptions
		wantCode importing.ErrorCode
	}{
		{name: "unknown schema", workbook: valid, options: parserOptions("v2"), wantCode: importing.ErrorUnknownSchemaVersion},
		{name: "missing sheet", workbook: fixtures.POIWorkbook(fixtures.WorkbookOptions{OmitSummarySheet: true}), options: parserOptions(importing.SchemaVersionV1), wantCode: importing.ErrorMissingSheet},
		{name: "missing header", workbook: fixtures.POIWorkbook(fixtures.WorkbookOptions{OmitSummaryHeader: "电话"}), options: parserOptions(importing.SchemaVersionV1), wantCode: importing.ErrorMissingHeader},
		{name: "fake xlsx", workbook: []byte("not a zip"), options: parserOptions(importing.SchemaVersionV1), wantCode: importing.ErrorInvalidArchive},
		{name: "file too large", workbook: valid, options: importing.ParserOptions{SchemaVersion: importing.SchemaVersionV1, Timezone: time.UTC, MaxFileBytes: 1, MaxRows: 500, MaxUnzippedBytes: 1 << 20}, wantCode: importing.ErrorFileTooLarge},
		{name: "row limit", workbook: valid, options: importing.ParserOptions{SchemaVersion: importing.SchemaVersionV1, Timezone: time.UTC, MaxFileBytes: 1 << 20, MaxRows: 2, MaxUnzippedBytes: 1 << 20}, wantCode: importing.ErrorRowLimitExceeded},
		{name: "unzipped limit", workbook: valid, options: importing.ParserOptions{SchemaVersion: importing.SchemaVersionV1, Timezone: time.UTC, MaxFileBytes: 1 << 20, MaxRows: 500, MaxUnzippedBytes: 1}, wantCode: importing.ErrorUnzippedLimitExceeded},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := importing.NewWorkbookParser().Parse(context.Background(), bytes.NewReader(test.workbook), int64(len(test.workbook)), test.options)
			if !importing.HasErrorCode(err, test.wantCode) {
				t.Fatalf("Parse() error = %v, want code %s", err, test.wantCode)
			}
		})
	}
}

func parserOptions(schemaVersion string) importing.ParserOptions {
	return importing.ParserOptions{SchemaVersion: schemaVersion, Timezone: time.UTC, MaxFileBytes: 1 << 20, MaxRows: 500, MaxUnzippedBytes: 1 << 20}
}
