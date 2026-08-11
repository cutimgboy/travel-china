package importing

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/google/uuid"
)

type ProcessingStore interface {
	ClaimProcess(ctx context.Context, batchID, jobID uuid.UUID, now time.Time) (Batch, bool, error)
	CommitProcess(ctx context.Context, batchID, jobID uuid.UUID, parsed ParsedWorkbook, now time.Time) error
	FailProcess(ctx context.Context, batchID, jobID uuid.UUID, errorCode string, now time.Time) error
}

type ProcessLimits struct {
	MaxFileBytes     int64
	MaxRows          int
	MaxUnzippedBytes int64
}

type Processor struct {
	store   ProcessingStore
	objects ObjectStore
	parser  WorkbookParser
	limits  ProcessLimits
	clock   Clock
}

func NewProcessor(store ProcessingStore, objects ObjectStore, parser WorkbookParser, limits ProcessLimits, clock Clock) *Processor {
	if clock == nil {
		clock = time.Now
	}
	return &Processor{store: store, objects: objects, parser: parser, limits: limits, clock: clock}
}

func (p *Processor) ProcessBatch(ctx context.Context, batchID, jobID uuid.UUID) error {
	now := p.clock().UTC()
	batch, proceed, err := p.store.ClaimProcess(ctx, batchID, jobID, now)
	if err != nil || !proceed {
		return err
	}
	body, info, err := p.objects.OpenPrivate(ctx, batch.StorageKey)
	if err != nil {
		return p.fail(ctx, batchID, jobID, "OBJECT_OPEN_FAILED", err, false)
	}
	defer body.Close()
	if !info.Private || info.Key != batch.StorageKey || info.ContentType != XLSXContentType || info.Size != batch.Size || info.Size < 1 || info.Size > p.limits.MaxFileBytes {
		return p.fail(ctx, batchID, jobID, "IMPORT_FILE_INVALID", errors.New("import object metadata does not match private batch"), true)
	}
	data, err := io.ReadAll(io.LimitReader(body, p.limits.MaxFileBytes+1))
	if err != nil {
		return p.fail(ctx, batchID, jobID, "OBJECT_READ_FAILED", err, false)
	}
	if int64(len(data)) != info.Size || int64(len(data)) > p.limits.MaxFileBytes {
		return p.fail(ctx, batchID, jobID, "IMPORT_FILE_INVALID", errors.New("import object size changed"), true)
	}
	location, err := time.LoadLocation(batch.SourceTimezone)
	if err != nil {
		return p.fail(ctx, batchID, jobID, "IMPORT_TIMEZONE_INVALID", err, true)
	}
	parsed, err := p.parser.Parse(ctx, bytes.NewReader(data), int64(len(data)), ParserOptions{
		SchemaVersion: batch.ParserVersion, Timezone: location, MaxFileBytes: p.limits.MaxFileBytes,
		MaxRows: p.limits.MaxRows, MaxUnzippedBytes: p.limits.MaxUnzippedBytes,
	})
	if err != nil {
		return p.fail(ctx, batchID, jobID, "IMPORT_FILE_INVALID", err, true)
	}
	if parsed.ParserVersion != batch.ParserVersion || parsed.NormalizerVersion != batch.NormalizerVersion {
		return p.fail(ctx, batchID, jobID, "IMPORT_VERSION_MISMATCH", errors.New("parsed workbook versions do not match batch"), true)
	}
	return p.store.CommitProcess(ctx, batchID, jobID, parsed, p.clock().UTC())
}

func (p *Processor) fail(ctx context.Context, batchID, jobID uuid.UUID, code string, cause error, permanent bool) error {
	if err := p.store.FailProcess(ctx, batchID, jobID, code, p.clock().UTC()); err != nil {
		return fmt.Errorf("record import failure: %w", errors.Join(cause, err))
	}
	if permanent {
		return jobs.Permanent(cause)
	}
	return cause
}

var _ BatchProcessor = (*Processor)(nil)
