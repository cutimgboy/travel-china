package importing

import (
	"archive/zip"
	"io"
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
	}
	return nil
}
