package importing

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/google/uuid"
)

type ProcessAttempt struct {
	JobID      uuid.UUID
	Attempt    int
	LeaseOwner string
}

type ProcessClaim struct {
	Batch  Batch
	CityID uuid.UUID
}

type PreparedRecord struct {
	Source ParsedRecord
	Record Record
}

type PreparedImport struct {
	Parsed  ParsedWorkbook
	Records []PreparedRecord
}

type ProcessingStore interface {
	ClaimProcess(ctx context.Context, batchID uuid.UUID, attempt ProcessAttempt, now time.Time) (ProcessClaim, bool, error)
	CommitProcess(ctx context.Context, batchID uuid.UUID, attempt ProcessAttempt, prepared PreparedImport, now time.Time) error
	FailProcess(ctx context.Context, batchID uuid.UUID, attempt ProcessAttempt, errorCode string, now time.Time) error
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
	target  poi.ImportTarget
	limits  ProcessLimits
	clock   Clock
}

func NewProcessor(store ProcessingStore, objects ObjectStore, parser WorkbookParser, target poi.ImportTarget, limits ProcessLimits, clock Clock) *Processor {
	if clock == nil {
		clock = time.Now
	}
	return &Processor{store: store, objects: objects, parser: parser, target: target, limits: limits, clock: clock}
}

func (p *Processor) ProcessBatch(ctx context.Context, batchID uuid.UUID, attempt ProcessAttempt) error {
	now := p.clock().UTC()
	claim, proceed, err := p.store.ClaimProcess(ctx, batchID, attempt, now)
	if err != nil {
		return p.fail(ctx, batchID, attempt, "IMPORT_CLAIM_FAILED", err, false)
	}
	if !proceed {
		return err
	}
	batch := claim.Batch
	body, info, err := p.objects.OpenPrivate(ctx, batch.StorageKey)
	if err != nil {
		return p.fail(ctx, batchID, attempt, "OBJECT_OPEN_FAILED", err, false)
	}
	defer body.Close()
	if !info.Private || info.Key != batch.StorageKey || info.ContentType != XLSXContentType || info.Size != batch.Size || info.Size < 1 || info.Size > p.limits.MaxFileBytes {
		return p.fail(ctx, batchID, attempt, "IMPORT_FILE_INVALID", errors.New("import object metadata does not match private batch"), true)
	}
	data, err := io.ReadAll(io.LimitReader(body, p.limits.MaxFileBytes+1))
	if err != nil {
		return p.fail(ctx, batchID, attempt, "OBJECT_READ_FAILED", err, false)
	}
	if int64(len(data)) != info.Size || int64(len(data)) > p.limits.MaxFileBytes {
		return p.fail(ctx, batchID, attempt, "IMPORT_FILE_INVALID", errors.New("import object size changed"), true)
	}
	digest := sha256.Sum256(data)
	if hex.EncodeToString(digest[:]) != batch.FileSHA256 {
		return p.fail(ctx, batchID, attempt, "IMPORT_FILE_INVALID", errors.New("import object digest changed"), true)
	}
	location, err := time.LoadLocation(batch.SourceTimezone)
	if err != nil {
		return p.fail(ctx, batchID, attempt, "IMPORT_TIMEZONE_INVALID", err, true)
	}
	parsed, err := p.parser.Parse(ctx, bytes.NewReader(data), int64(len(data)), ParserOptions{
		SchemaVersion: batch.ParserVersion, Timezone: location, MaxFileBytes: p.limits.MaxFileBytes,
		MaxRows: p.limits.MaxRows, MaxUnzippedBytes: p.limits.MaxUnzippedBytes,
	})
	if err != nil {
		return p.fail(ctx, batchID, attempt, "IMPORT_FILE_INVALID", err, true)
	}
	if parsed.ParserVersion != batch.ParserVersion || parsed.NormalizerVersion != batch.NormalizerVersion {
		return p.fail(ctx, batchID, attempt, "IMPORT_VERSION_MISMATCH", errors.New("parsed workbook versions do not match batch"), true)
	}
	prepared := PreparedImport{Parsed: parsed, Records: make([]PreparedRecord, 0, len(parsed.Records))}
	for _, source := range parsed.Records {
		record := prepareProcessedRecord(batchID, claim.CityID, source)
		if record.Status != RecordStatusInvalid {
			if p.target == nil {
				return p.fail(ctx, batchID, attempt, "MATCH_TARGET_UNAVAILABLE", errors.New("POI import target is required"), false)
			}
			matches, matchErr := GenerateMatches(ctx, p.target, record, batch.MatcherVersion)
			if matchErr != nil {
				return p.fail(ctx, batchID, attempt, "MATCH_GENERATION_FAILED", matchErr, false)
			}
			record.Matches = matches
			if len(matches) != 0 {
				record.Status = RecordStatusSuggestedMatch
			}
		}
		prepared.Records = append(prepared.Records, PreparedRecord{Source: source, Record: record})
	}
	if err := p.store.CommitProcess(ctx, batchID, attempt, prepared, p.clock().UTC()); err != nil {
		return p.fail(ctx, batchID, attempt, "IMPORT_COMMIT_FAILED", err, false)
	}
	return nil
}

func (p *Processor) fail(ctx context.Context, batchID uuid.UUID, attempt ProcessAttempt, code string, cause error, permanent bool) error {
	for {
		failureCtx, finish := jobs.BeginHandlerCleanup(ctx, 10*time.Second)
		err := p.store.FailProcess(failureCtx, batchID, attempt, code, p.clock().UTC())
		var outcome error
		if err != nil {
			outcome = fmt.Errorf("record import failure: %w", errors.Join(cause, jobs.CleanupIncomplete(err)))
		} else if permanent {
			outcome = jobs.Permanent(cause)
		} else {
			outcome = cause
		}
		interrupted := finish(err, outcome)
		if interrupted && err != nil {
			continue
		}
		return outcome
	}
}

func prepareProcessedRecord(batchID, cityID uuid.UUID, source ParsedRecord) Record {
	quality := make([]string, len(source.QualityCodes))
	for index, code := range source.QualityCodes {
		quality[index] = string(code)
	}
	status := RecordStatusUnmatched
	category := poi.Category(source.Candidate.PoiCategory)
	if category == "" {
		status = RecordStatusInvalid
	}
	var location *poi.GeoPoint
	if source.Candidate.Location != nil {
		location = &poi.GeoPoint{Longitude: source.Candidate.Location.Longitude, Latitude: source.Candidate.Location.Latitude}
	}
	return Record{
		ID: processedRecordID(batchID, source.RowNumber), BatchID: batchID, RowNumber: source.RowNumber,
		Status: status, Version: 1,
		Canonical: ReviewedFields{
			CityID: cityID, Category: category, Name: source.Candidate.Name, NormalizedName: source.Candidate.NormalizedName,
			Address: source.Candidate.Address, NormalizedAddress: source.Candidate.NormalizedAddress,
			Phone: source.Candidate.Phone, Location: location,
		},
		PrivateEvidence: PrivateEvidence{
			ExternalRating: source.Raw.Rating, ExternalRanking: source.Raw.Rank,
			ExternalReviewCount: source.Raw.ReviewCount, CommentReferenceCount: source.CommentReferenceCount,
		},
		QualityCodes: quality,
	}
}

func processedRecordID(batchID uuid.UUID, row int) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("travel-china:poi-import-record:"+batchID.String()+":"+strconv.Itoa(row)))
}

var _ BatchProcessor = (*Processor)(nil)
