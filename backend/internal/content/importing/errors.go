package importing

import "errors"

type ErrorCode string

const (
	ErrorUnknownSchemaVersion  ErrorCode = "unknown_schema_version"
	ErrorInvalidArchive        ErrorCode = "invalid_archive"
	ErrorFileTooLarge          ErrorCode = "file_too_large"
	ErrorUnzippedLimitExceeded ErrorCode = "unzipped_limit_exceeded"
	ErrorRowLimitExceeded      ErrorCode = "row_limit_exceeded"
	ErrorMissingSheet          ErrorCode = "missing_sheet"
	ErrorUnexpectedSheet       ErrorCode = "unexpected_sheet"
	ErrorMissingHeader         ErrorCode = "missing_header"
	ErrorInvalidCommentRef     ErrorCode = "invalid_comment_reference"
)

type ParseError struct{ Code ErrorCode }

func (e *ParseError) Error() string { return string(e.Code) }

func HasErrorCode(err error, code ErrorCode) bool {
	var parseError *ParseError
	return errors.As(err, &parseError) && parseError.Code == code
}
