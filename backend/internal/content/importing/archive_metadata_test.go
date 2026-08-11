package importing

import (
	"bytes"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/tests/fixtures"
)

func TestValidateArchiveRejectsExternalRelationshipsBeforeExcelize(t *testing.T) {
	workbook := fixtures.POIWorkbook(fixtures.WorkbookOptions{ExternalRelationship: true})
	err := validateArchive(bytes.NewReader(workbook), int64(len(workbook)), archiveTestOptions(500))
	if !HasErrorCode(err, ErrorInvalidArchive) {
		t.Fatalf("validateArchive() error = %v, want %s", err, ErrorInvalidArchive)
	}
}

func TestValidateArchiveRejectsWorkbookMetadataBeforeCellsAreOpened(t *testing.T) {
	tests := []struct {
		name     string
		workbook []byte
		maxRows  int
		wantCode ErrorCode
	}{
		{
			name: "unexpected sheet before malformed cell XML",
			workbook: fixtures.POIWorkbook(fixtures.WorkbookOptions{
				ExtraSheet: true, MalformedExtraSheet: true,
			}),
			maxRows: 500, wantCode: ErrorUnexpectedSheet,
		},
		{
			name: "row limit before malformed cell XML",
			workbook: fixtures.POIWorkbook(fixtures.WorkbookOptions{
				AdditionalSummaryRows: 2, MalformedSummaryAfterRows: true,
			}),
			maxRows: 1, wantCode: ErrorRowLimitExceeded,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateArchive(bytes.NewReader(test.workbook), int64(len(test.workbook)), archiveTestOptions(test.maxRows))
			if !HasErrorCode(err, test.wantCode) {
				t.Fatalf("validateArchive() error = %v, want %s", err, test.wantCode)
			}
		})
	}
}

func archiveTestOptions(maxRows int) ParserOptions {
	return ParserOptions{SchemaVersion: SchemaVersionV1, Timezone: time.UTC, MaxFileBytes: 1 << 20, MaxRows: maxRows, MaxUnzippedBytes: 1 << 20}
}
