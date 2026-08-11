package importing_test

import (
	"archive/zip"
	"bytes"
	"context"
	"testing"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/tests/fixtures"
)

func TestParserRejectsUnsafeAndUnexpectedWorkbookStructure(t *testing.T) {
	tests := []struct {
		name     string
		workbook []byte
		wantCode importing.ErrorCode
	}{
		{name: "macro payload", workbook: archiveWithEntry("xl/vbaProject.bin"), wantCode: importing.ErrorInvalidArchive},
		{name: "external link", workbook: archiveWithEntry("xl/externalLinks/externalLink1.xml"), wantCode: importing.ErrorInvalidArchive},
		{name: "unexpected sheet", workbook: fixtures.POIWorkbook(fixtures.WorkbookOptions{ExtraSheet: true}), wantCode: importing.ErrorUnexpectedSheet},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := importing.NewWorkbookParser().Parse(context.Background(), bytes.NewReader(test.workbook), int64(len(test.workbook)), parserOptions(importing.SchemaVersionV1))
			if !importing.HasErrorCode(err, test.wantCode) {
				t.Fatalf("Parse() error = %v, want code %s", err, test.wantCode)
			}
		})
	}
}

func archiveWithEntry(name string) []byte {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	entry, err := writer.Create(name)
	if err != nil {
		panic(err)
	}
	if _, err := entry.Write([]byte("synthetic")); err != nil {
		panic(err)
	}
	if err := writer.Close(); err != nil {
		panic(err)
	}
	return buffer.Bytes()
}
