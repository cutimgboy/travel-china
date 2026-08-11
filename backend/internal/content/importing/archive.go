package importing

import (
	"archive/zip"
	"encoding/xml"
	"io"
	"path"
	"strings"
)

const maxArchiveEntries = 128

func validateArchive(r io.ReaderAt, size int64, opts ParserOptions) error {
	if size <= 0 {
		return &ParseError{Code: ErrorInvalidArchive}
	}
	if opts.MaxFileBytes <= 0 || size > opts.MaxFileBytes {
		return &ParseError{Code: ErrorFileTooLarge}
	}
	archive, err := zip.NewReader(r, size)
	if err != nil || len(archive.File) == 0 || len(archive.File) > maxArchiveEntries {
		return &ParseError{Code: ErrorInvalidArchive}
	}
	entries := make(map[string]*zip.File, len(archive.File))
	var total uint64
	for _, entry := range archive.File {
		if entry.FileInfo().IsDir() || strings.Contains(entry.Name, "..") {
			return &ParseError{Code: ErrorInvalidArchive}
		}
		if strings.HasPrefix(entry.Name, "xl/externalLinks/") || strings.EqualFold(entry.Name, "xl/vbaProject.bin") {
			return &ParseError{Code: ErrorInvalidArchive}
		}
		if opts.MaxUnzippedBytes <= 0 || entry.UncompressedSize64 > uint64(opts.MaxUnzippedBytes) {
			return &ParseError{Code: ErrorUnzippedLimitExceeded}
		}
		total += entry.UncompressedSize64
		if total > uint64(opts.MaxUnzippedBytes) {
			return &ParseError{Code: ErrorUnzippedLimitExceeded}
		}
		entries[entry.Name] = entry
	}
	return validateWorkbookMetadata(entries, opts)
}

type workbookSheet struct {
	name           string
	relationshipID string
}

func validateWorkbookMetadata(entries map[string]*zip.File, opts ParserOptions) error {
	for name, entry := range entries {
		if strings.HasSuffix(name, ".rels") {
			if _, external, err := parseRelationships(entry); err != nil || external {
				return &ParseError{Code: ErrorInvalidArchive}
			}
		}
	}
	workbook := entries["xl/workbook.xml"]
	relationships := entries["xl/_rels/workbook.xml.rels"]
	if workbook == nil || relationships == nil {
		return &ParseError{Code: ErrorInvalidArchive}
	}
	sheets, err := parseWorkbookSheets(workbook)
	if err != nil {
		return &ParseError{Code: ErrorInvalidArchive}
	}
	if err := validateWorkbookSheets(sheets); err != nil {
		return err
	}
	targets, _, err := parseRelationships(relationships)
	if err != nil {
		return &ParseError{Code: ErrorInvalidArchive}
	}
	dataRows := 0
	for _, sheet := range sheets {
		target, ok := targets[sheet.relationshipID]
		if !ok {
			return &ParseError{Code: ErrorInvalidArchive}
		}
		entry, ok := entries[workbookTargetPath(target)]
		if !ok {
			return &ParseError{Code: ErrorInvalidArchive}
		}
		rows, err := countWorksheetRows(entry, opts.MaxRows-dataRows+1)
		if err != nil {
			return &ParseError{Code: ErrorInvalidArchive}
		}
		if rows > 0 {
			dataRows += rows - 1 // headers are not imported records.
		}
		if dataRows > opts.MaxRows {
			return &ParseError{Code: ErrorRowLimitExceeded}
		}
	}
	return nil
}

func parseRelationships(entry *zip.File) (map[string]string, bool, error) {
	reader, err := entry.Open()
	if err != nil {
		return nil, false, err
	}
	defer reader.Close()
	relationships := make(map[string]string)
	decoder := xml.NewDecoder(reader)
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return relationships, false, nil
		}
		if err != nil {
			return nil, false, err
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "Relationship" {
			continue
		}
		id, target, targetMode := relationshipAttributes(start)
		if strings.EqualFold(targetMode, "External") {
			return nil, true, nil
		}
		if id != "" && target != "" {
			relationships[id] = target
		}
	}
}

func relationshipAttributes(start xml.StartElement) (id, target, targetMode string) {
	for _, attribute := range start.Attr {
		switch attribute.Name.Local {
		case "Id":
			id = attribute.Value
		case "Target":
			target = attribute.Value
		case "TargetMode":
			targetMode = attribute.Value
		}
	}
	return id, target, targetMode
}

func parseWorkbookSheets(entry *zip.File) ([]workbookSheet, error) {
	reader, err := entry.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	decoder := xml.NewDecoder(reader)
	var sheets []workbookSheet
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return sheets, nil
		}
		if err != nil {
			return nil, err
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "sheet" {
			continue
		}
		name, relationshipID := "", ""
		for _, attribute := range start.Attr {
			switch attribute.Name.Local {
			case "name":
				name = attribute.Value
			case "id":
				relationshipID = attribute.Value
			}
		}
		sheets = append(sheets, workbookSheet{name: name, relationshipID: relationshipID})
	}
}

func validateWorkbookSheets(sheets []workbookSheet) error {
	seen := make(map[string]workbookSheet, len(sheets))
	for _, sheet := range sheets {
		if sheet.name == "" || sheet.relationshipID == "" {
			return &ParseError{Code: ErrorInvalidArchive}
		}
		seen[sheet.name] = sheet
	}
	if _, ok := seen[summarySheetName]; !ok {
		return &ParseError{Code: ErrorMissingSheet}
	}
	if _, ok := seen[commentSheetName]; !ok {
		return &ParseError{Code: ErrorMissingSheet}
	}
	if len(sheets) != 2 || len(seen) != 2 {
		return &ParseError{Code: ErrorUnexpectedSheet}
	}
	return nil
}

func workbookTargetPath(target string) string {
	if strings.Contains(target, "\\") {
		return ""
	}
	resolved := ""
	if strings.HasPrefix(target, "/") {
		if !strings.HasPrefix(target, "/xl/") {
			return ""
		}
		resolved = path.Clean(strings.TrimPrefix(target, "/"))
	} else {
		resolved = path.Clean(path.Join("xl", target))
	}
	if resolved == "xl" || !strings.HasPrefix(resolved, "xl/") {
		return ""
	}
	return resolved
}

func countWorksheetRows(entry *zip.File, limit int) (int, error) {
	reader, err := entry.Open()
	if err != nil {
		return 0, err
	}
	defer reader.Close()
	decoder := xml.NewDecoder(reader)
	rows := 0
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return rows, nil
		}
		if err != nil {
			return 0, err
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "row" {
			continue
		}
		rows++
		if rows > limit {
			return rows, nil
		}
	}
}
