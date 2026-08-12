package adminapi

import (
	"context"
	"errors"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	generated "github.com/cutimgboy/travel-china/backend/gen/adminapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"github.com/google/uuid"
)

const (
	maxImportFileBytes     int64 = 32 << 20
	maxImportRows                = 10_000
	maxImportUnzippedBytes int64 = 64 << 20
	maxImportTextBytes     int64 = 500
	importMatcherVersion         = "v1"
)

type ImportApplication interface {
	CreateBatch(context.Context, poi.Actor, importing.CreateBatch) (importing.Batch, error)
	GetBatch(context.Context, uuid.UUID) (importing.Batch, error)
	ListRecords(context.Context, importing.RecordQuery) (importing.RecordPage, error)
	ResolveRecord(context.Context, poi.Actor, importing.ResolveRecord) (importing.Record, error)
}

type parsedImportMultipart struct {
	file          *os.File
	filename      string
	contentType   string
	size          int64
	parserVersion string
	scope         string
}

func (p *parsedImportMultipart) cleanup() {
	if p == nil || p.file == nil {
		return
	}
	name := p.file.Name()
	_ = p.file.Close()
	_ = os.Remove(name)
}

func readImportMultipart(reader *multipart.Reader, maxFileBytes int64) (*parsedImportMultipart, error) {
	if reader == nil || maxFileBytes < 1 {
		return nil, importValidationError()
	}
	parsed := &parsedImportMultipart{}
	fail := func() (*parsedImportMultipart, error) {
		parsed.cleanup()
		return nil, importValidationError()
	}
	seen := map[string]bool{}
	for partCount := 0; ; partCount++ {
		if partCount > 8 {
			return fail()
		}
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fail()
		}
		name := part.FormName()
		if seen[name] || (name != "file" && name != "parserVersion" && name != "scope") {
			_ = part.Close()
			return fail()
		}
		seen[name] = true
		switch name {
		case "file":
			filename := filepath.Base(strings.TrimSpace(part.FileName()))
			contentType := strings.TrimSpace(part.Header.Get("Content-Type"))
			if filename == "." || filename == "" || !strings.EqualFold(filepath.Ext(filename), ".xlsx") || contentType != importing.XLSXContentType {
				_ = part.Close()
				return fail()
			}
			temp, err := os.CreateTemp("", "poi-admin-upload-*.xlsx")
			if err != nil {
				_ = part.Close()
				return fail()
			}
			parsed.file = temp
			count, copyErr := io.Copy(temp, io.LimitReader(part, maxFileBytes+1))
			_ = part.Close()
			if copyErr != nil || count < 1 || count > maxFileBytes {
				return fail()
			}
			parsed.filename, parsed.contentType, parsed.size = filename, contentType, count
		case "parserVersion", "scope":
			value, err := io.ReadAll(io.LimitReader(part, maxImportTextBytes+1))
			_ = part.Close()
			if err != nil || len(value) > int(maxImportTextBytes) {
				return fail()
			}
			if name == "parserVersion" {
				parsed.parserVersion = strings.TrimSpace(string(value))
			} else {
				parsed.scope = strings.TrimSpace(string(value))
			}
		}
	}
	if !seen["file"] || !seen["parserVersion"] || !seen["scope"] || parsed.file == nil || !validBoundedText(parsed.parserVersion, 100) || !validBoundedText(parsed.scope, 500) {
		return fail()
	}
	if _, err := parsed.file.Seek(0, io.SeekStart); err != nil {
		return fail()
	}
	return parsed, nil
}

func validBoundedText(value string, max int) bool {
	return value != "" && utf8.ValidString(value) && utf8.RuneCountInString(value) <= max
}

func importValidationError() error { return &importing.DomainError{Code: importing.CodeFileInvalid} }

func (h *Handler) CreatePoiImport(ctx context.Context, request generated.CreatePoiImportRequestObject) (generated.CreatePoiImportResponseObject, error) {
	if h.imports == nil {
		return nil, ErrNotImplemented
	}
	actor, err := h.actor(ctx, domain.PermissionPOIImport)
	if err != nil {
		return createImportProblem(ctx, err), nil
	}
	key := string(request.Params.IdempotencyKey)
	if !validBoundedText(strings.TrimSpace(key), 200) || request.Body == nil {
		return createImportProblem(ctx, importValidationError()), nil
	}
	parsed, err := readImportMultipart(request.Body, maxImportFileBytes)
	if err != nil {
		return createImportProblem(ctx, err), nil
	}
	defer parsed.cleanup()
	zone, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return nil, err
	}
	command := importing.CreateBatch{
		Filename: parsed.filename, ContentType: parsed.contentType, Body: parsed.file, Size: parsed.size,
		ParserVersion: parsed.parserVersion, NormalizerVersion: importing.NormalizerVersionV1,
		MatcherVersion: importMatcherVersion, Scope: parsed.scope, SourceTimezone: zone.String(), MaxFileBytes: maxImportFileBytes,
		ParserOptions: importing.ParserOptions{SchemaVersion: parsed.parserVersion, Timezone: zone, MaxFileBytes: maxImportFileBytes, MaxRows: maxImportRows, MaxUnzippedBytes: maxImportUnzippedBytes},
	}
	batch, err := h.imports.CreateBatch(withIdempotencyKey(ctx, key), actor, command)
	if err != nil {
		if unexpectedImport(err) {
			return nil, err
		}
		return createImportProblem(ctx, err), nil
	}
	return generated.CreatePoiImport202JSONResponse(importBatchSummary(batch)), nil
}

func (h *Handler) GetPoiImport(ctx context.Context, request generated.GetPoiImportRequestObject) (generated.GetPoiImportResponseObject, error) {
	if h.imports == nil {
		return nil, ErrNotImplemented
	}
	if _, err := h.actor(ctx, domain.PermissionPOIImport); err != nil {
		return getImportProblem(ctx, err), nil
	}
	id := uuid.UUID(request.BatchId)
	if id == uuid.Nil {
		return getImportProblem(ctx, importNotFoundError()), nil
	}
	batch, err := h.imports.GetBatch(ctx, id)
	if err != nil {
		if unexpectedImport(err) {
			return nil, err
		}
		return getImportProblem(ctx, err), nil
	}
	return generated.GetPoiImport200JSONResponse(importBatchSummary(batch)), nil
}

func (h *Handler) ListPoiImportRecords(ctx context.Context, request generated.ListPoiImportRecordsRequestObject) (generated.ListPoiImportRecordsResponseObject, error) {
	if h.imports == nil {
		return nil, ErrNotImplemented
	}
	if _, err := h.actor(ctx, domain.PermissionPOIImport); err != nil {
		return listImportProblem(ctx, err), nil
	}
	batchID := uuid.UUID(request.BatchId)
	limitValue := limit(request.Params.Limit)
	if batchID == uuid.Nil || limitValue < 1 || limitValue > 100 {
		return listImportProblem(ctx, importNotFoundError()), nil
	}
	after, err := decodeImportRecordCursor(cursor(request.Params.Cursor))
	if err != nil {
		return listImportProblem(ctx, err), nil
	}
	query := importing.RecordQuery{BatchID: batchID, Limit: limitValue, After: after}
	if request.Params.Status != nil {
		if !request.Params.Status.Valid() {
			return listImportProblem(ctx, importNotFoundError()), nil
		}
		status := importing.RecordStatus(*request.Params.Status)
		query.Status = &status
	}
	page, err := h.imports.ListRecords(ctx, query)
	if err != nil {
		if unexpectedImport(err) {
			return nil, err
		}
		return listImportProblem(ctx, err), nil
	}
	response := generated.ImportRecordPage{Limit: page.Limit, Items: make([]generated.ImportRecordSummary, len(page.Items))}
	for index := range page.Items {
		response.Items[index] = importRecordSummary(page.Items[index])
	}
	if next := encodeImportRecordCursor(page.Next); next != "" {
		response.NextCursor = &next
	}
	return generated.ListPoiImportRecords200JSONResponse(response), nil
}

func (h *Handler) ResolvePoiImportRecord(ctx context.Context, request generated.ResolvePoiImportRecordRequestObject) (generated.ResolvePoiImportRecordResponseObject, error) {
	if h.imports == nil {
		return nil, ErrNotImplemented
	}
	actor, err := h.actor(ctx, domain.PermissionPOIImport)
	if err != nil {
		return resolveImportProblem(ctx, err), nil
	}
	key := strings.TrimSpace(string(request.Params.IdempotencyKey))
	if request.Body == nil || !validBoundedText(key, 200) {
		return resolveImportProblem(ctx, importValidationError()), nil
	}
	recordID := uuid.UUID(request.RecordId)
	decision := importing.Decision(request.Body.Decision)
	var target *uuid.UUID
	if request.Body.TargetPoiId != nil {
		id := uuid.UUID(*request.Body.TargetPoiId)
		target = &id
	}
	if recordID == uuid.Nil || request.Body.Version < 1 || !validResolutionDecision(decision, target) {
		return resolveImportProblem(ctx, importValidationError()), nil
	}
	command := importing.ResolveRecord{RecordID: recordID, ExpectedVersion: request.Body.Version, Decision: decision, TargetPOIID: target, IdempotencyKey: key}
	record, err := h.imports.ResolveRecord(withIdempotencyKey(ctx, key), actor, command)
	if err != nil {
		if unexpectedImport(err) {
			return nil, err
		}
		return resolveImportProblem(ctx, err), nil
	}
	return generated.ResolvePoiImportRecord200JSONResponse(importRecordSummary(record)), nil
}

func validResolutionDecision(decision importing.Decision, target *uuid.UUID) bool {
	if target != nil && *target == uuid.Nil {
		return false
	}
	switch decision {
	case importing.DecisionLinkExisting:
		return target != nil
	case importing.DecisionCreateDraft, importing.DecisionIgnore:
		return target == nil
	default:
		return false
	}
}

func importBatchSummary(value importing.Batch) generated.ImportBatchSummary {
	valid := value.ValidRecords
	return generated.ImportBatchSummary{Id: value.ID, Status: generated.ImportBatchStatus(value.Status), Version: value.Version, TotalRecords: value.TotalRecords, ValidRecords: &valid, ErrorCode: value.ErrorCode, CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt}
}

func importRecordSummary(value importing.Record) generated.ImportRecordSummary {
	quality := append([]string(nil), value.QualityCodes...)
	result := generated.ImportRecordSummary{Id: value.ID, BatchId: value.BatchID, RowNumber: value.RowNumber, Status: generated.ImportRecordStatus(value.Status), Version: value.Version, QualityCodes: quality}
	if len(value.Matches) != 0 {
		candidates := make([]generated.ImportMatchCandidate, len(value.Matches))
		for index, match := range value.Matches {
			reasons := make([]string, len(match.ReasonCodes))
			for reasonIndex, reason := range match.ReasonCodes {
				reasons[reasonIndex] = string(reason)
			}
			candidates[index] = generated.ImportMatchCandidate{PoiId: match.POIID, Score: match.Score, ReasonCodes: reasons}
		}
		result.Candidates = &candidates
	}
	return result
}

func importNotFoundError() error { return &importing.DomainError{Code: importing.CodeNotFound} }
