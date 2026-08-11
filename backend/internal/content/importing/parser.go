package importing

import (
	"context"
	"io"
	"strings"

	"github.com/xuri/excelize/v2"
)

const (
	summarySheetName = "店铺汇总表"
	commentSheetName = "评论明细表"
)

var expectedSummaryHeaders = []string{
	"UUID", "所属城市", "一级分类", "二级分类", "店铺名称", "评分", "排行榜", "标签",
	"营业时间", "是否收费", "电话", "详细地址", "概述", "经度", "纬度", "图片链接", "评论数", "采集时间",
}

var expectedCommentHeaders = []string{"店铺UUID", "店铺名称", "用户名", "评论内容", "评论时间"}

type parser struct{}

func NewWorkbookParser() WorkbookParser { return parser{} }

func (parser) Parse(ctx context.Context, r io.ReaderAt, size int64, opts ParserOptions) (ParsedWorkbook, error) {
	if opts.SchemaVersion != SchemaVersionV1 {
		return ParsedWorkbook{}, &ParseError{Code: ErrorUnknownSchemaVersion}
	}
	if err := ctx.Err(); err != nil {
		return ParsedWorkbook{}, err
	}
	if err := validateArchive(r, size, opts); err != nil {
		return ParsedWorkbook{}, err
	}
	file, err := excelize.OpenReader(io.NewSectionReader(r, 0, size), excelize.Options{UnzipSizeLimit: opts.MaxUnzippedBytes, UnzipXMLSizeLimit: opts.MaxUnzippedBytes})
	if err != nil {
		return ParsedWorkbook{}, &ParseError{Code: ErrorInvalidArchive}
	}
	defer file.Close()

	if err := validateSheetNames(file.GetSheetList()); err != nil {
		return ParsedWorkbook{}, err
	}
	summaryRows, err := file.GetRows(summarySheetName, excelize.Options{RawCellValue: true})
	if err != nil {
		return ParsedWorkbook{}, &ParseError{Code: ErrorMissingSheet}
	}
	commentRows, err := file.GetRows(commentSheetName, excelize.Options{RawCellValue: true})
	if err != nil {
		return ParsedWorkbook{}, &ParseError{Code: ErrorMissingSheet}
	}
	if err := validateHeaders(summaryRows, expectedSummaryHeaders); err != nil {
		return ParsedWorkbook{}, err
	}
	if err := validateHeaders(commentRows, expectedCommentHeaders); err != nil {
		return ParsedWorkbook{}, err
	}
	if len(summaryRows)-1+len(commentRows)-1 > opts.MaxRows {
		return ParsedWorkbook{}, &ParseError{Code: ErrorRowLimitExceeded}
	}

	commentCounts, commentTotal, err := countCommentReferences(ctx, commentRows)
	if err != nil {
		return ParsedWorkbook{}, err
	}
	parsed := ParsedWorkbook{ParserVersion: SchemaVersionV1, NormalizerVersion: NormalizerVersionV1, Records: make([]ParsedRecord, 0, len(summaryRows)-1), CommentReferenceCount: commentTotal}
	seenSourceIDs := make(map[string]struct{}, len(summaryRows)-1)
	for rowIndex, row := range summaryRows[1:] {
		if err := ctx.Err(); err != nil {
			return ParsedWorkbook{}, err
		}
		raw := summaryEvidence(row)
		if raw.SourceRecordID == "" {
			return ParsedWorkbook{}, &ParseError{Code: ErrorInvalidCommentRef}
		}
		if _, exists := seenSourceIDs[raw.SourceRecordID]; exists {
			return ParsedWorkbook{}, &ParseError{Code: ErrorInvalidCommentRef}
		}
		seenSourceIDs[raw.SourceRecordID] = struct{}{}
		candidate, quality := normalizeRecord(raw, opts.Timezone)
		count := commentCounts[raw.SourceRecordID]
		if count > 0 {
			parsed.ShopsWithComments++
		}
		parsed.Records = append(parsed.Records, ParsedRecord{RowNumber: rowIndex + 2, Raw: raw, Candidate: candidate, QualityCodes: quality, CommentReferenceCount: count})
	}
	for sourceID := range commentCounts {
		if _, exists := seenSourceIDs[sourceID]; !exists {
			return ParsedWorkbook{}, &ParseError{Code: ErrorInvalidCommentRef}
		}
	}
	return parsed, nil
}

func validateSheetNames(names []string) error {
	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		seen[name] = struct{}{}
	}
	if _, ok := seen[summarySheetName]; !ok {
		return &ParseError{Code: ErrorMissingSheet}
	}
	if _, ok := seen[commentSheetName]; !ok {
		return &ParseError{Code: ErrorMissingSheet}
	}
	if len(names) != 2 {
		return &ParseError{Code: ErrorUnexpectedSheet}
	}
	return nil
}

func validateHeaders(rows [][]string, expected []string) error {
	if len(rows) == 0 || len(rows[0]) < len(expected) {
		return &ParseError{Code: ErrorMissingHeader}
	}
	for index, header := range expected {
		if strings.TrimSpace(rows[0][index]) != header {
			return &ParseError{Code: ErrorMissingHeader}
		}
	}
	return nil
}

func countCommentReferences(ctx context.Context, rows [][]string) (map[string]int, int, error) {
	counts := make(map[string]int, len(rows)-1)
	for _, row := range rows[1:] {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		if len(row) < 1 || strings.TrimSpace(row[0]) == "" {
			return nil, 0, &ParseError{Code: ErrorInvalidCommentRef}
		}
		counts[strings.TrimSpace(row[0])]++
	}
	return counts, len(rows) - 1, nil
}

func summaryEvidence(row []string) RawEvidence {
	value := func(index int) string {
		if index >= len(row) {
			return ""
		}
		return row[index]
	}
	return RawEvidence{
		SourceRecordID: value(0), City: value(1), MainCategory: value(2), Subcategory: value(3), Name: value(4), Rating: value(5), Rank: value(6), Tags: value(7),
		OpeningHours: value(8), Price: value(9), Phone: value(10), Address: value(11), Summary: value(12), Longitude: value(13), Latitude: value(14), MediaURL: value(15), ReviewCount: value(16), CollectedAt: value(17),
	}
}
