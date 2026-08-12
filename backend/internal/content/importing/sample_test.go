package importing_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
)

// TestPrivateSampleWorkbook is intentionally opt-in. It reports only approved aggregate counts.
func TestPrivateSampleWorkbook(t *testing.T) {
	path := os.Getenv("POI_IMPORT_SAMPLE_PATH")
	if path == "" {
		t.Skip("POI_IMPORT_SAMPLE_PATH is not set")
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal("private sample path cannot be opened")
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		t.Fatal("private sample metadata cannot be read")
	}
	parsed, err := importing.NewWorkbookParser().Parse(context.Background(), file, info.Size(), importing.ParserOptions{
		SchemaVersion:    importing.SchemaVersionV1,
		Timezone:         time.FixedZone("Asia/Shanghai", 8*60*60),
		MaxFileBytes:     32 << 20,
		MaxRows:          10_000,
		MaxUnzippedBytes: 64 << 20,
	})
	if err != nil {
		t.Fatalf("private sample parse failed with stable error code: %v", errorCode(err))
	}
	if len(parsed.Records) != 14 || parsed.CommentReferenceCount != 229 || parsed.ShopsWithComments != 13 {
		t.Fatalf("private sample aggregate counts mismatch: locations=%d comment_refs=%d shops_with_comments=%d", len(parsed.Records), parsed.CommentReferenceCount, parsed.ShopsWithComments)
	}
	var removedRecent, missingCoordinates, missingMedia, crossMidnight, invalidPhone int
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
		if record.HasQualityCode(importing.QualityInvalidPhone) {
			invalidPhone++
		}
		for _, period := range record.Candidate.OpeningPeriods {
			if period.ClosesNextDay {
				crossMidnight++
				break
			}
		}
	}
	if removedRecent != 11 || missingCoordinates != 14 || missingMedia != 14 || invalidPhone != 1 || crossMidnight != 9 {
		t.Fatalf("private sample anomaly counts mismatch: recent=%d coordinates=%d media=%d phone=%d cross_midnight=%d", removedRecent, missingCoordinates, missingMedia, invalidPhone, crossMidnight)
	}
	t.Logf("aggregate summary: locations=%d comment_refs=%d shops_with_comments=%d recent_suffix_removed=%d missing_coordinates=%d missing_media=%d invalid_phone=%d cross_midnight=%d", len(parsed.Records), parsed.CommentReferenceCount, parsed.ShopsWithComments, removedRecent, missingCoordinates, missingMedia, invalidPhone, crossMidnight)
}

func errorCode(err error) string {
	for _, code := range []importing.ErrorCode{
		importing.ErrorUnknownSchemaVersion, importing.ErrorInvalidArchive, importing.ErrorFileTooLarge,
		importing.ErrorUnzippedLimitExceeded, importing.ErrorRowLimitExceeded, importing.ErrorMissingSheet,
		importing.ErrorUnexpectedSheet, importing.ErrorMissingHeader, importing.ErrorInvalidCommentRef,
	} {
		if importing.HasErrorCode(err, code) {
			return string(code)
		}
	}
	return "unclassified"
}
