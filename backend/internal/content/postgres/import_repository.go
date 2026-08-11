package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/content/postgres/dbgen"
	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const importMatchIdentityPrefix = "travel-china:poi-import-match:"

type importRepository struct{ pool *pgxpool.Pool }

func NewImportStore(pool *pgxpool.Pool) importing.Store { return &importRepository{pool: pool} }

func NewImportProcessingStore(pool *pgxpool.Pool) importing.ProcessingStore {
	return &importRepository{pool: pool}
}

func (r *importRepository) ClaimProcess(ctx context.Context, batchID uuid.UUID, attempt importing.ProcessAttempt, now time.Time) (importing.ProcessClaim, bool, error) {
	if !validProcessAttempt(attempt) {
		return importing.ProcessClaim{}, false, &importing.DomainError{Code: importing.CodeStateConflict}
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return importing.ProcessClaim{}, false, err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	queries := dbgen.New(tx)
	current, err := queries.LockImportBatchForProcessing(ctx, pgUUID(batchID))
	if errors.Is(err, pgx.ErrNoRows) {
		return importing.ProcessClaim{}, false, importNotFound()
	}
	if err != nil {
		return importing.ProcessClaim{}, false, err
	}
	job, err := lockImportProcessAttempt(ctx, queries, attempt, time.Now().UTC())
	if err != nil {
		return importing.ProcessClaim{}, false, err
	}
	if err := validateImportProcessIdentity(job, batchID, current.ParserVersion); err != nil {
		return importing.ProcessClaim{}, false, err
	}
	switch importing.BatchStatus(current.Status) {
	case importing.BatchStatusReadyForReview, importing.BatchStatusApplying, importing.BatchStatusCompleted:
		if !current.JobID.Valid || uuidValue(current.JobID) != attempt.JobID {
			return importing.ProcessClaim{}, false, &importing.DomainError{Code: importing.CodeStateConflict}
		}
		if err := tx.Commit(ctx); err != nil {
			return importing.ProcessClaim{}, false, err
		}
		return importing.ProcessClaim{Batch: importBatch(current)}, false, nil
	case importing.BatchStatusUploaded, importing.BatchStatusProcessing, importing.BatchStatusFailed:
	default:
		return importing.ProcessClaim{}, false, &importing.DomainError{Code: importing.CodeStateConflict}
	}
	cityID, err := queries.ResolveImportScopeCity(ctx, textValue(current.ScopeCity))
	if errors.Is(err, pgx.ErrNoRows) {
		return importing.ProcessClaim{}, false, &importing.DomainError{Code: importing.CodeStateConflict}
	}
	if err != nil {
		return importing.ProcessClaim{}, false, err
	}
	claimed, err := queries.ClaimImportBatchProcessing(ctx, dbgen.ClaimImportBatchProcessingParams{JobID: pgUUID(attempt.JobID), Now: pgTime(now), ID: pgUUID(batchID)})
	if err != nil {
		return importing.ProcessClaim{}, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return importing.ProcessClaim{}, false, err
	}
	return importing.ProcessClaim{Batch: importBatch(claimed), CityID: uuidValue(cityID)}, true, nil
}

func (r *importRepository) CommitProcess(ctx context.Context, batchID uuid.UUID, attempt importing.ProcessAttempt, prepared importing.PreparedImport, now time.Time) error {
	if !validProcessAttempt(attempt) {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	queries := dbgen.New(tx)
	batch, err := queries.LockImportBatchForProcessing(ctx, pgUUID(batchID))
	if errors.Is(err, pgx.ErrNoRows) {
		return importNotFound()
	}
	if err != nil {
		return err
	}
	if batch.Status == string(importing.BatchStatusReadyForReview) && batch.JobID.Valid && uuidValue(batch.JobID) == attempt.JobID {
		job, err := lockImportProcessAttempt(ctx, queries, attempt, time.Now().UTC())
		if err != nil {
			return err
		}
		if err := validateImportProcessIdentity(job, batchID, batch.ParserVersion); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	if batch.Status != string(importing.BatchStatusProcessing) || !batch.JobID.Valid || uuidValue(batch.JobID) != attempt.JobID || batch.ParserVersion != prepared.Parsed.ParserVersion || batch.NormalizerVersion != prepared.Parsed.NormalizerVersion || len(prepared.Records) != len(prepared.Parsed.Records) {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	}
	cityID, err := queries.ResolveImportScopeCity(ctx, textValue(batch.ScopeCity))
	if errors.Is(err, pgx.ErrNoRows) {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	}
	if err != nil {
		return err
	}
	for index, record := range prepared.Records {
		if record.Source.RowNumber != prepared.Parsed.Records[index].RowNumber || record.Record.ID != processedRecordID(batchID, record.Source.RowNumber) || record.Record.BatchID != batchID || record.Record.RowNumber != record.Source.RowNumber || record.Record.Canonical.CityID != uuidValue(cityID) {
			return &importing.DomainError{Code: importing.CodeStateConflict}
		}
	}
	if err := lockAndValidateImportMatchCandidates(ctx, queries, prepared.Records, batch.MatcherVersion); err != nil {
		return err
	}
	valid := 0
	for _, record := range prepared.Records {
		params, recordValid, err := processedImportRecordParams(batchID, uuidValue(cityID), batch.NormalizerVersion, record, now)
		if err != nil {
			return err
		}
		if recordValid {
			valid++
		}
		if err := queries.UpsertProcessedImportRecord(ctx, params); err != nil {
			return err
		}
		if err := persistPreparedMatches(ctx, queries, record.Record, batch.MatcherVersion); err != nil {
			return err
		}
	}
	if _, err := queries.CompleteImportBatchProcessing(ctx, dbgen.CompleteImportBatchProcessingParams{
		TotalRecords: int32(len(prepared.Records)), ValidRecords: int32(valid), PendingReviewRecords: int32(valid),
		FailedRecords: int32(len(prepared.Records) - valid), Now: pgTime(now), ID: pgUUID(batchID), JobID: pgUUID(attempt.JobID),
	}); errors.Is(err, pgx.ErrNoRows) {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	} else if err != nil {
		return err
	}
	// Records and batch progress remain invisible in this transaction until the
	// final, short Job lock proves this exact attempt still owns a live lease.
	// A heartbeat or reclaim can update the Job while the long writes run; a
	// reclaim observed here fences the attempt and rolls every write back.
	job, err := lockImportProcessAttempt(ctx, queries, attempt, time.Now().UTC())
	if err != nil {
		return err
	}
	if err := validateImportProcessIdentity(job, batchID, batch.ParserVersion); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *importRepository) FailProcess(ctx context.Context, batchID uuid.UUID, attempt importing.ProcessAttempt, errorCode string, now time.Time) error {
	if !validProcessAttempt(attempt) {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	queries := dbgen.New(tx)
	batch, err := queries.LockImportBatchForProcessing(ctx, pgUUID(batchID))
	if errors.Is(err, pgx.ErrNoRows) {
		return importNotFound()
	}
	if err != nil {
		return err
	}
	job, err := lockImportProcessAttempt(ctx, queries, attempt, time.Now().UTC())
	if err != nil {
		return err
	}
	if err := validateImportProcessIdentity(job, batchID, batch.ParserVersion); err != nil {
		return err
	}
	if batch.Status == string(importing.BatchStatusFailed) && batch.JobID.Valid && uuidValue(batch.JobID) == attempt.JobID && textValue(batch.ErrorCode) == errorCode {
		return tx.Commit(ctx)
	}
	canFailUploaded := batch.Status == string(importing.BatchStatusUploaded) && !batch.JobID.Valid
	canFailProcessing := batch.Status == string(importing.BatchStatusProcessing) && batch.JobID.Valid && uuidValue(batch.JobID) == attempt.JobID
	if !canFailUploaded && !canFailProcessing {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	}
	if _, err := queries.FailImportBatchProcessing(ctx, dbgen.FailImportBatchProcessingParams{ErrorCode: pgText(errorCode), Now: pgTime(now), ID: pgUUID(batchID), JobID: pgUUID(attempt.JobID)}); errors.Is(err, pgx.ErrNoRows) {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	} else if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func processedImportRecordParams(batchID, cityID uuid.UUID, normalizerVersion string, prepared importing.PreparedRecord, now time.Time) (dbgen.UpsertProcessedImportRecordParams, bool, error) {
	record := prepared.Source
	location := (*poi.GeoPoint)(nil)
	if record.Candidate.Location != nil {
		location = &poi.GeoPoint{Longitude: record.Candidate.Location.Longitude, Latitude: record.Candidate.Location.Latitude}
	}
	payload, err := json.Marshal(map[string]any{
		"raw":             record.Raw,
		"reviewed":        map[string]any{"cityId": cityID, "location": location},
		"privateEvidence": map[string]any{"commentReferenceCount": record.CommentReferenceCount},
	})
	if err != nil {
		return dbgen.UpsertProcessedImportRecordParams{}, false, err
	}
	periods, err := json.Marshal(processedOpeningPeriods(record.Candidate.OpeningPeriods))
	if err != nil {
		return dbgen.UpsertProcessedImportRecordParams{}, false, err
	}
	price, err := pgOptionalNumeric(record.Candidate.AveragePriceCNY)
	if err != nil {
		return dbgen.UpsertProcessedImportRecordParams{}, false, err
	}
	quality := make([]string, len(record.QualityCodes))
	for index, code := range record.QualityCodes {
		quality[index] = string(code)
	}
	status := string(prepared.Record.Status)
	valid := prepared.Record.Status != importing.RecordStatusInvalid
	if (valid && prepared.Record.Status != importing.RecordStatusUnmatched && prepared.Record.Status != importing.RecordStatusSuggestedMatch) || (!valid && len(prepared.Record.Matches) != 0) {
		return dbgen.UpsertProcessedImportRecordParams{}, false, &importing.DomainError{Code: importing.CodeStateConflict}
	}
	return dbgen.UpsertProcessedImportRecordParams{
		ID: pgUUID(prepared.Record.ID), BatchID: pgUUID(batchID), RowNumber: int32(record.RowNumber),
		SourceRecordID: pgOptionalText(record.Raw.SourceRecordID), RawPayload: payload,
		RawName: pgOptionalText(record.Raw.Name), NormalizedName: pgOptionalText(record.Candidate.NormalizedName), NormalizationVersion: normalizerVersion,
		RawAddress: pgOptionalText(record.Raw.Address), NormalizedAddress: pgOptionalText(record.Candidate.NormalizedAddress),
		RawPhone: pgOptionalText(record.Raw.Phone), NormalizedPhone: pgOptionalTextValue(record.Candidate.Phone),
		RawCity: pgOptionalText(record.Raw.City), RawPrimaryCategory: pgOptionalText(record.Raw.MainCategory), RawSecondaryCategory: pgOptionalText(record.Raw.Subcategory),
		RawTags: splitImportTags(record.Raw.Tags), RawOpeningHours: pgOptionalText(record.Raw.OpeningHours), RawPrice: pgOptionalText(record.Raw.Price),
		RawRating: pgOptionalText(record.Raw.Rating), RawRanking: pgOptionalText(record.Raw.Rank), RawReviewCount: pgOptionalText(record.Raw.ReviewCount), RawSummary: pgOptionalText(record.Raw.Summary),
		CollectedAt: pgOptionalTime(record.Candidate.CollectedAt), ParsedPoiCategory: pgOptionalText(record.Candidate.PoiCategory),
		ParsedExploreCategory: pgOptionalText(record.Candidate.ExploreCategory), ParsedExploreSubcategory: pgOptionalText(record.Candidate.ExploreSubcategory),
		ParsedPriceCny: price, ParsedOpeningPeriods: periods, QualityCodes: quality, Status: status, Now: pgTime(now),
	}, valid, nil
}

func processedRecordID(batchID uuid.UUID, row int) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("travel-china:poi-import-record:"+batchID.String()+":"+strconv.Itoa(row)))
}

func validProcessAttempt(attempt importing.ProcessAttempt) bool {
	return attempt.JobID != uuid.Nil && attempt.Attempt > 0 && attempt.LeaseOwner != ""
}

func lockImportProcessAttempt(ctx context.Context, queries *dbgen.Queries, attempt importing.ProcessAttempt, now time.Time) (dbgen.LockImportProcessAttemptRow, error) {
	row, err := queries.LockImportProcessAttempt(ctx, pgUUID(attempt.JobID))
	if errors.Is(err, pgx.ErrNoRows) {
		return dbgen.LockImportProcessAttemptRow{}, &importing.DomainError{Code: importing.CodeStateConflict}
	}
	if err != nil {
		return dbgen.LockImportProcessAttemptRow{}, err
	}
	if row.Kind != "poi_import.process" || row.Status != string(jobs.StatusRunning) || int(row.Attempts) != attempt.Attempt || !row.LeaseOwner.Valid || row.LeaseOwner.String != attempt.LeaseOwner || !row.LeaseExpiresAt.Valid || !row.LeaseExpiresAt.Time.After(now) {
		return dbgen.LockImportProcessAttemptRow{}, &importing.DomainError{Code: importing.CodeStateConflict}
	}
	return row, nil
}

func validateImportProcessIdentity(job dbgen.LockImportProcessAttemptRow, batchID uuid.UUID, parserVersion string) error {
	if job.DedupeKey != batchID.String()+":"+parserVersion {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	}
	payload, err := importing.DecodeProcessJobPayload(job.Payload)
	if err != nil || payload.BatchID != batchID || payload.ParserVersion != parserVersion {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	}
	return nil
}

func persistPreparedMatches(ctx context.Context, queries *dbgen.Queries, record importing.Record, matcherVersion string) error {
	if err := validateImportMatches(matcherVersion, record.Matches); err != nil {
		return err
	}
	if err := queries.DeleteImportMatchesForVersion(ctx, dbgen.DeleteImportMatchesForVersionParams{RecordID: pgUUID(record.ID), MatcherVersion: matcherVersion}); err != nil {
		return err
	}
	for _, match := range record.Matches {
		score, err := pgMatchScore(match.Score)
		if err != nil {
			return err
		}
		reasons := make([]string, len(match.ReasonCodes))
		for index, reason := range match.ReasonCodes {
			reasons[index] = string(reason)
		}
		if err := queries.InsertImportMatch(ctx, dbgen.InsertImportMatchParams{
			ID: pgUUID(importMatchID(record.ID, matcherVersion, match.POIID)), RecordID: pgUUID(record.ID), PoiID: pgUUID(match.POIID),
			MatcherVersion: matcherVersion, Score: score, ReasonCodes: reasons, CandidateRank: int32(match.Rank),
		}); err != nil {
			return err
		}
	}
	return nil
}

func lockAndValidateImportMatchCandidates(ctx context.Context, queries *dbgen.Queries, records []importing.PreparedRecord, matcherVersion string) error {
	expectedCities := make(map[uuid.UUID]uuid.UUID)
	for _, prepared := range records {
		if err := validateImportMatches(matcherVersion, prepared.Record.Matches); err != nil {
			return err
		}
		for _, match := range prepared.Record.Matches {
			if expected, exists := expectedCities[match.POIID]; exists && expected != prepared.Record.Canonical.CityID {
				return &importing.DomainError{Code: importing.CodeStateConflict}
			}
			expectedCities[match.POIID] = prepared.Record.Canonical.CityID
		}
	}
	if len(expectedCities) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(expectedCities))
	for id := range expectedCities {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(left, right int) bool { return ids[left].String() < ids[right].String() })
	queryIDs := make([]pgtype.UUID, len(ids))
	for index, id := range ids {
		queryIDs[index] = pgUUID(id)
	}
	locked, err := queries.LockImportMatchCandidates(ctx, queryIDs)
	if err != nil {
		return err
	}
	if len(locked) != len(ids) {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	}
	for index, row := range locked {
		id := uuidValue(row.ID)
		if id != ids[index] || row.Deleted || uuidValue(row.CityID) != expectedCities[id] {
			return &importing.DomainError{Code: importing.CodeStateConflict}
		}
	}
	return nil
}

func pgOptionalTextValue(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}
	return pgOptionalText(*value)
}

func pgOptionalTime(value *time.Time) pgtype.Timestamptz {
	if value == nil {
		return pgtype.Timestamptz{}
	}
	return pgTime(*value)
}

func pgOptionalNumeric(value *string) (pgtype.Numeric, error) {
	if value == nil || *value == "" {
		return pgtype.Numeric{}, nil
	}
	var result pgtype.Numeric
	if err := result.Scan(*value); err != nil {
		return pgtype.Numeric{}, &importing.DomainError{Code: importing.CodeStateConflict}
	}
	return result, nil
}

func splitImportTags(value string) []string {
	return strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == '，' || r == '、' || r == ';' })
}

func processedOpeningPeriods(values []importing.OpeningPeriod) []poi.OpeningPeriodInput {
	result := make([]poi.OpeningPeriodInput, 0, len(values)*7)
	for _, value := range values {
		start, startErr := time.Parse("15:04", value.Start)
		end, endErr := time.Parse("15:04", value.End)
		if startErr != nil || endErr != nil || value.WeekdayScope != "all" {
			continue
		}
		for weekday := int16(1); weekday <= 7; weekday++ {
			result = append(result, poi.OpeningPeriodInput{Weekday: weekday, OpensAt: start, ClosesAt: end, CrossesMidnight: value.ClosesNextDay})
		}
	}
	return result
}

func (r *importRepository) UpsertBatch(ctx context.Context, value importing.Batch, event importing.ProcessRequested) (importing.Batch, bool, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return importing.Batch{}, false, err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	queries := dbgen.New(tx)
	if err := queries.LockImportBatchSHA(ctx, value.FileSHA256); err != nil {
		return importing.Batch{}, false, err
	}

	lookup := dbgen.FindImportBatchParams{FileSha256: value.FileSHA256, ParserVersion: value.ParserVersion}
	row, err := queries.FindImportBatch(ctx, lookup)
	if err == nil {
		if err := tx.Commit(ctx); err != nil {
			return importing.Batch{}, false, err
		}
		return importBatch(row), false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return importing.Batch{}, false, err
	}

	var sourceBatchID *uuid.UUID
	earliest, err := queries.FindEarliestImportBatchBySHA(ctx, value.FileSHA256)
	if err == nil {
		id := uuidValue(earliest.ID)
		sourceBatchID = &id
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return importing.Batch{}, false, err
	}
	row, err = queries.InsertImportBatch(ctx, dbgen.InsertImportBatchParams{
		ID: pgUUID(value.ID), StorageKey: value.StorageKey, OriginalFilename: value.Filename,
		FileSha256: value.FileSHA256, FileSize: value.Size, MimeType: value.ContentType,
		ScopeCity: pgOptionalText(value.Scope), SourceTimezone: value.SourceTimezone,
		ParserVersion: value.ParserVersion, NormalizerVersion: value.NormalizerVersion,
		MatcherVersion: value.MatcherVersion, UploadedByID: pgUUID(value.UploadedBy.ID),
		SourceBatchID: pgUUIDPointer(sourceBatchID), CreatedAt: pgTime(value.CreatedAt),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		// The unique constraint remains the final arbiter even though the SHA
		// advisory lock serializes normal callers.
		row, err = queries.FindImportBatch(ctx, lookup)
		if err != nil {
			return importing.Batch{}, false, err
		}
		if err := tx.Commit(ctx); err != nil {
			return importing.Batch{}, false, err
		}
		return importBatch(row), false, nil
	}
	if err != nil {
		return importing.Batch{}, false, err
	}
	payload, err := json.Marshal(map[string]string{"batchId": uuidValue(row.ID).String(), "parserVersion": row.ParserVersion})
	if err != nil {
		return importing.Batch{}, false, err
	}
	if err := queries.InsertImportOutbox(ctx, dbgen.InsertImportOutboxParams{
		ID: pgUUID(uuid.New()), AggregateID: row.ID, Payload: payload, OccurredAt: pgTime(event.OccurredAt),
	}); err != nil {
		return importing.Batch{}, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return importing.Batch{}, false, err
	}
	return importBatch(row), true, nil
}

func (r *importRepository) GetBatch(ctx context.Context, id uuid.UUID) (importing.Batch, error) {
	row, err := dbgen.New(r.pool).GetImportBatch(ctx, pgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return importing.Batch{}, importNotFound()
	}
	if err != nil {
		return importing.Batch{}, err
	}
	return importBatch(row), nil
}

func (r *importRepository) ListRecords(ctx context.Context, query importing.RecordQuery) (importing.RecordPage, error) {
	if _, err := r.GetBatch(ctx, query.BatchID); err != nil {
		return importing.RecordPage{}, err
	}
	limit := query.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}
	var afterRowNumber *int32
	if query.After != nil {
		cursor, err := r.GetRecord(ctx, *query.After)
		if err != nil {
			return importing.RecordPage{}, err
		}
		if cursor.BatchID != query.BatchID {
			return importing.RecordPage{}, importNotFound()
		}
		rowNumber := int32(cursor.RowNumber)
		afterRowNumber = &rowNumber
	}
	rows, err := dbgen.New(r.pool).ListImportRecords(ctx, dbgen.ListImportRecordsParams{
		BatchID: pgUUID(query.BatchID), Status: pgRecordStatus(query.Status),
		AfterRowNumber: pgInt4(afterRowNumber), AfterID: pgUUIDPointer(query.After),
		RowLimit: int32(limit + 1),
	})
	if err != nil {
		return importing.RecordPage{}, err
	}
	page := importing.RecordPage{Limit: limit}
	if len(rows) > limit {
		next := uuidValue(rows[limit-1].ID)
		page.Next = &next
		rows = rows[:limit]
	}
	queries := dbgen.New(r.pool)
	for _, row := range rows {
		record, err := importRecordWithMatches(ctx, queries, row)
		if err != nil {
			return importing.RecordPage{}, err
		}
		page.Items = append(page.Items, record)
	}
	return page, nil
}

func (r *importRepository) GetRecord(ctx context.Context, id uuid.UUID) (importing.Record, error) {
	row, err := dbgen.New(r.pool).GetImportRecord(ctx, pgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return importing.Record{}, importNotFound()
	}
	if err != nil {
		return importing.Record{}, err
	}
	return importRecordWithMatches(ctx, dbgen.New(r.pool), row)
}

func (r *importRepository) ReplaceMatches(ctx context.Context, recordID uuid.UUID, matcherVersion string, matches []importing.Match) error {
	if err := validateImportMatches(matcherVersion, matches); err != nil {
		return err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	queries := dbgen.New(tx)
	if _, err := queries.LockImportRecordForMatchReplacement(ctx, pgUUID(recordID)); errors.Is(err, pgx.ErrNoRows) {
		return importNotFound()
	} else if err != nil {
		return err
	}
	_, err = queries.FindAcceptedImportMatchForVersion(ctx, dbgen.FindAcceptedImportMatchForVersionParams{RecordID: pgUUID(recordID), MatcherVersion: matcherVersion})
	if err == nil {
		return &importing.DomainError{Code: importing.CodeAlreadyResolved}
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err := queries.DeleteImportMatchesForVersion(ctx, dbgen.DeleteImportMatchesForVersionParams{RecordID: pgUUID(recordID), MatcherVersion: matcherVersion}); err != nil {
		return err
	}
	for _, match := range matches {
		score, err := pgMatchScore(match.Score)
		if err != nil {
			return err
		}
		reasons := make([]string, len(match.ReasonCodes))
		for index, reason := range match.ReasonCodes {
			reasons[index] = string(reason)
		}
		if err := queries.InsertImportMatch(ctx, dbgen.InsertImportMatchParams{
			ID: pgUUID(importMatchID(recordID, matcherVersion, match.POIID)), RecordID: pgUUID(recordID),
			PoiID: pgUUID(match.POIID), MatcherVersion: matcherVersion, Score: score,
			ReasonCodes: reasons, CandidateRank: int32(match.Rank),
		}); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *importRepository) Resolve(ctx context.Context, request importing.ResolutionRequest, work importing.ResolutionWork) (importing.Record, error) {
	claim, completed, err := r.claimResolution(ctx, request)
	if err != nil || completed {
		return claim.Record, err
	}
	commit, err := work(ctx, claim)
	if err != nil {
		return importing.Record{}, err
	}
	return r.finalizeResolution(ctx, request, claim, commit)
}

func (r *importRepository) claimResolution(ctx context.Context, request importing.ResolutionRequest) (importing.ResolutionClaim, bool, error) {
	command := request.Command
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return importing.ResolutionClaim{}, false, err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	queries := dbgen.New(tx)
	batchID, err := queries.GetImportRecordBatchID(ctx, pgUUID(command.RecordID))
	if errors.Is(err, pgx.ErrNoRows) {
		return importing.ResolutionClaim{}, false, importNotFound()
	}
	if err != nil {
		return importing.ResolutionClaim{}, false, err
	}
	batch, err := queries.LockImportBatchForResolution(ctx, batchID)
	if errors.Is(err, pgx.ErrNoRows) {
		return importing.ResolutionClaim{}, false, &importing.DomainError{Code: importing.CodeStateConflict}
	}
	if err != nil {
		return importing.ResolutionClaim{}, false, err
	}
	batchStatus := importing.BatchStatus(batch.Status)
	if batchStatus != importing.BatchStatusReadyForReview && batchStatus != importing.BatchStatusApplying && batchStatus != importing.BatchStatusCompleted {
		return importing.ResolutionClaim{}, false, &importing.DomainError{Code: importing.CodeStateConflict}
	}
	locked, err := queries.LockImportRecordForResolution(ctx, pgUUID(command.RecordID))
	if errors.Is(err, pgx.ErrNoRows) {
		return importing.ResolutionClaim{}, false, importNotFound()
	}
	if err != nil {
		return importing.ResolutionClaim{}, false, err
	}
	current, err := importRecordWithMatches(ctx, queries, locked)
	if err != nil {
		return importing.ResolutionClaim{}, false, err
	}
	if current.FinalDecision != "" {
		completed, err := importResolutionCompleted(ctx, queries, current.ID)
		if err != nil {
			return importing.ResolutionClaim{}, false, err
		}
		if completed {
			if !importing.IsResolutionReplay(current, command) {
				if importing.IsResolutionClaim(current, command) {
					return importing.ResolutionClaim{}, false, &importing.DomainError{Code: importing.CodeStateConflict}
				}
				return importing.ResolutionClaim{}, false, &importing.DomainError{Code: importing.CodeAlreadyResolved}
			}
			if current.DecidedAt == nil {
				return importing.ResolutionClaim{}, false, &importing.DomainError{Code: importing.CodeStateConflict}
			}
			if err := tx.Commit(ctx); err != nil {
				return importing.ResolutionClaim{}, false, err
			}
			return importing.ResolutionClaim{Record: current, ClaimedAt: *current.DecidedAt}, true, nil
		}
		if !importing.IsResolutionClaim(current, command) {
			if importing.IsResolutionReplay(current, command) {
				return importing.ResolutionClaim{}, false, &importing.DomainError{Code: importing.CodeStateConflict}
			}
			return importing.ResolutionClaim{}, false, &importing.DomainError{Code: importing.CodeAlreadyResolved}
		}
		if current.DecidedBy == nil || *current.DecidedBy != request.Actor.ID {
			return importing.ResolutionClaim{}, false, &importing.DomainError{Code: importing.CodeAlreadyResolved}
		}
		if current.Version != command.ExpectedVersion+1 || current.DecidedAt == nil {
			return importing.ResolutionClaim{}, false, &importing.DomainError{Code: importing.CodeVersionConflict}
		}
		original := current
		original.FinalDecision, original.LinkedPOIID, original.DecidedBy, original.DecidedAt = "", nil, nil, nil
		original.Version = command.ExpectedVersion
		if err := tx.Commit(ctx); err != nil {
			return importing.ResolutionClaim{}, false, err
		}
		return importing.ResolutionClaim{Record: original, ClaimedAt: *current.DecidedAt}, false, nil
	}
	if current.Version != command.ExpectedVersion {
		return importing.ResolutionClaim{}, false, &importing.DomainError{Code: importing.CodeVersionConflict}
	}
	if request.Actor.ID == uuid.Nil || request.ClaimedAt.IsZero() {
		return importing.ResolutionClaim{}, false, &importing.DomainError{Code: importing.CodeStateConflict}
	}
	if err := importing.ValidateResolutionCommand(current, command); err != nil {
		return importing.ResolutionClaim{}, false, err
	}
	if batchStatus == importing.BatchStatusCompleted {
		return importing.ResolutionClaim{}, false, &importing.DomainError{Code: importing.CodeStateConflict}
	}
	if batchStatus == importing.BatchStatusReadyForReview {
		if _, err := queries.StartImportBatchApplying(ctx, dbgen.StartImportBatchApplyingParams{Now: pgTime(request.ClaimedAt), ID: batchID}); errors.Is(err, pgx.ErrNoRows) {
			return importing.ResolutionClaim{}, false, &importing.DomainError{Code: importing.CodeStateConflict}
		} else if err != nil {
			return importing.ResolutionClaim{}, false, err
		}
	}
	var linked *uuid.UUID
	if command.Decision == importing.DecisionLinkExisting {
		linked = command.TargetPOIID
	}
	claimedAt := request.ClaimedAt.UTC()
	claimedRow, err := queries.ClaimImportRecordCAS(ctx, dbgen.ClaimImportRecordCASParams{
		ID: pgUUID(current.ID), FinalDecision: pgText(string(command.Decision)), LinkedPoiID: pgUUIDPointer(linked),
		DecidedByID: pgUUID(request.Actor.ID), DecidedAt: pgTime(claimedAt), Version: command.ExpectedVersion,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return importing.ResolutionClaim{}, false, &importing.DomainError{Code: importing.CodeVersionConflict}
	}
	if err != nil {
		return importing.ResolutionClaim{}, false, err
	}
	if !claimedRow.DecidedAt.Valid {
		return importing.ResolutionClaim{}, false, &importing.DomainError{Code: importing.CodeStateConflict}
	}
	if err := tx.Commit(ctx); err != nil {
		return importing.ResolutionClaim{}, false, err
	}
	return importing.ResolutionClaim{Record: current, ClaimedAt: claimedRow.DecidedAt.Time}, false, nil
}

func (r *importRepository) finalizeResolution(ctx context.Context, request importing.ResolutionRequest, claim importing.ResolutionClaim, commit importing.ResolutionCommit) (importing.Record, error) {
	command := request.Command
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return importing.Record{}, err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	queries := dbgen.New(tx)
	batchID, err := queries.GetImportRecordBatchID(ctx, pgUUID(command.RecordID))
	if errors.Is(err, pgx.ErrNoRows) {
		return importing.Record{}, importNotFound()
	}
	if err != nil {
		return importing.Record{}, err
	}
	batch, err := queries.LockImportBatchForResolution(ctx, batchID)
	if errors.Is(err, pgx.ErrNoRows) {
		return importing.Record{}, &importing.DomainError{Code: importing.CodeStateConflict}
	}
	if err != nil {
		return importing.Record{}, err
	}
	if importing.BatchStatus(batch.Status) != importing.BatchStatusApplying && importing.BatchStatus(batch.Status) != importing.BatchStatusCompleted {
		return importing.Record{}, &importing.DomainError{Code: importing.CodeStateConflict}
	}
	locked, err := queries.LockImportRecordForResolution(ctx, pgUUID(command.RecordID))
	if errors.Is(err, pgx.ErrNoRows) {
		return importing.Record{}, importNotFound()
	}
	if err != nil {
		return importing.Record{}, err
	}
	current, err := importRecordWithMatches(ctx, queries, locked)
	if err != nil {
		return importing.Record{}, err
	}
	completed, err := importResolutionCompleted(ctx, queries, current.ID)
	if err != nil {
		return importing.Record{}, err
	}
	if completed {
		if !importing.IsResolutionReplay(current, command) {
			if importing.IsResolutionClaim(current, command) {
				return importing.Record{}, &importing.DomainError{Code: importing.CodeStateConflict}
			}
			return importing.Record{}, &importing.DomainError{Code: importing.CodeAlreadyResolved}
		}
		if err := tx.Commit(ctx); err != nil {
			return importing.Record{}, err
		}
		return current, nil
	}
	if err := validateResolutionFinalize(current, request, claim, commit); err != nil {
		return importing.Record{}, err
	}
	row, err := queries.FinalizeImportRecordClaim(ctx, dbgen.FinalizeImportRecordClaimParams{
		ID: pgUUID(commit.Record.ID), Status: string(commit.Record.Status), LinkedPoiID: pgUUIDPointer(commit.Record.LinkedPOIID),
		UpdatedAt: pgTime(commit.Audit.OccurredAt), Version: current.Version, FinalDecision: pgText(string(command.Decision)),
		DecidedByID: pgUUID(request.Actor.ID), DecidedAt: pgTime(claim.ClaimedAt),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return importing.Record{}, &importing.DomainError{Code: importing.CodeStateConflict}
	}
	if err != nil {
		return importing.Record{}, err
	}
	if command.Decision == importing.DecisionLinkExisting {
		if err := decideImportMatches(ctx, queries, current.ID, batch.MatcherVersion, command.TargetPOIID, commit.Record.DecidedBy, commit.Record.DecidedAt); err != nil {
			return importing.Record{}, err
		}
	}
	for _, change := range commit.FieldChanges {
		if err := queries.InsertImportFieldChange(ctx, dbgen.InsertImportFieldChangeParams{
			ID: pgUUID(change.ID), RecordID: pgUUID(change.RecordID), PoiID: pgUUID(change.POIID),
			FieldCode: string(change.FieldCode), CurrentValue: change.CurrentValue,
			SuggestedValue: change.SuggestedValue, SuggestionVersion: change.SuggestionVersion,
			SourcePoiVersion: change.SourcePOIVersion,
		}); err != nil {
			return importing.Record{}, err
		}
	}
	audit := commit.Audit
	if err := queries.InsertAuditLog(ctx, dbgen.InsertAuditLogParams{
		ID: pgUUID(audit.ID), ActorID: pgUUIDPointer(audit.ActorID), ActorName: pgOptionalText(audit.ActorName),
		Action: audit.Action, ObjectKind: audit.ObjectKind, ObjectID: pgUUID(audit.ObjectID),
		BeforeState: audit.BeforeState, AfterState: audit.AfterState, RequestID: audit.RequestID,
		ClientIp: pgClientIP(audit.ClientIP.String(), audit.ClientIP.IsValid()), OccurredAt: pgTime(audit.OccurredAt),
	}); err != nil {
		return importing.Record{}, err
	}
	if _, err := queries.RefreshImportBatchReviewProgress(ctx, dbgen.RefreshImportBatchReviewProgressParams{ID: batchID, Now: pgTime(audit.OccurredAt)}); errors.Is(err, pgx.ErrNoRows) {
		return importing.Record{}, &importing.DomainError{Code: importing.CodeStateConflict}
	} else if err != nil {
		return importing.Record{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return importing.Record{}, err
	}
	return r.GetRecord(ctx, uuidValue(row.ID))
}

func importResolutionCompleted(ctx context.Context, queries *dbgen.Queries, recordID uuid.UUID) (bool, error) {
	_, err := queries.FindImportResolutionAudit(ctx, pgUUID(recordID))
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func validateResolutionFinalize(current importing.Record, request importing.ResolutionRequest, claim importing.ResolutionClaim, commit importing.ResolutionCommit) error {
	command := request.Command
	if !importing.IsResolutionClaim(current, command) || current.DecidedBy == nil || *current.DecidedBy != request.Actor.ID || current.DecidedAt == nil || !current.DecidedAt.Equal(claim.ClaimedAt) || current.Version != command.ExpectedVersion+1 {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	}
	if commit.Record.ID != current.ID || commit.ExpectedVersion != command.ExpectedVersion || commit.Record.FinalDecision != command.Decision || commit.Record.Version != current.Version || commit.Record.DecidedBy == nil || *commit.Record.DecidedBy != request.Actor.ID || commit.Record.DecidedAt == nil || !commit.Record.DecidedAt.Equal(claim.ClaimedAt) {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	}
	if commit.Audit.ObjectKind != "poi_import_record" || commit.Audit.ObjectID != current.ID || commit.Audit.BeforeVersion != command.ExpectedVersion || commit.Audit.AfterVersion != current.Version || commit.Audit.ActorID == nil || *commit.Audit.ActorID != request.Actor.ID {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	}
	if (command.Decision == importing.DecisionIgnore && commit.Audit.Action != "poi_import.record.ignored") ||
		(command.Decision != importing.DecisionIgnore && commit.Audit.Action != "poi_import.record.resolved") {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	}
	if (command.Decision == importing.DecisionLinkExisting && !sameImportPOI(commit.Record.LinkedPOIID, command.TargetPOIID)) ||
		(command.Decision == importing.DecisionCreateDraft && commit.Record.LinkedPOIID == nil) ||
		(command.Decision == importing.DecisionIgnore && commit.Record.LinkedPOIID != nil) {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	}
	return nil
}

func sameImportPOI(left, right *uuid.UUID) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func decideImportMatches(ctx context.Context, queries *dbgen.Queries, recordID uuid.UUID, matcherVersion string, target, actor *uuid.UUID, decidedAt *time.Time) error {
	if target == nil || actor == nil || decidedAt == nil || matcherVersion == "" {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	}
	lookup := dbgen.FindImportMatchByPOIAndVersionParams{RecordID: pgUUID(recordID), PoiID: pgUUID(*target), MatcherVersion: matcherVersion}
	if _, err := queries.FindImportMatchByPOIAndVersion(ctx, lookup); errors.Is(err, pgx.ErrNoRows) {
		rank, err := queries.NextImportMatchRank(ctx, dbgen.NextImportMatchRankParams{RecordID: pgUUID(recordID), MatcherVersion: matcherVersion})
		if err != nil {
			return err
		}
		score, err := pgMatchScore(0)
		if err != nil {
			return err
		}
		if err := queries.InsertImportMatch(ctx, dbgen.InsertImportMatchParams{
			ID: importMatchPGID(recordID, matcherVersion, *target), RecordID: pgUUID(recordID), PoiID: pgUUID(*target),
			MatcherVersion: matcherVersion, Score: score, ReasonCodes: []string{string(importing.ReasonManualSelection)}, CandidateRank: rank,
		}); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	return queries.DecideImportMatchesForResolution(ctx, dbgen.DecideImportMatchesForResolutionParams{
		RecordID: pgUUID(recordID), MatcherVersion: matcherVersion, PoiID: pgUUID(*target),
		DecidedByID: pgUUID(*actor), DecidedAt: pgTime(*decidedAt),
	})
}

func importMatchPGID(recordID uuid.UUID, matcherVersion string, poiID uuid.UUID) pgtype.UUID {
	return pgUUID(importMatchID(recordID, matcherVersion, poiID))
}

type importMatchQueries interface {
	ListImportMatchesByRecord(context.Context, pgtype.UUID) ([]dbgen.ListImportMatchesByRecordRow, error)
}

func importRecordWithMatches(ctx context.Context, queries importMatchQueries, value dbgen.ContentPoiImportRecord) (importing.Record, error) {
	record, err := importRecord(value)
	if err != nil {
		return importing.Record{}, err
	}
	rows, err := queries.ListImportMatchesByRecord(ctx, value.ID)
	if err != nil {
		return importing.Record{}, err
	}
	for _, row := range rows {
		score, err := floatPointer(row.Score)
		if err != nil || score == nil {
			return importing.Record{}, fmt.Errorf("decode controlled import match score")
		}
		reasons := make([]importing.MatchReason, len(row.ReasonCodes))
		for index, reason := range row.ReasonCodes {
			reasons[index] = importing.MatchReason(reason)
		}
		record.Matches = append(record.Matches, importing.Match{POIID: uuidValue(row.PoiID), MatcherVersion: row.MatcherVersion, Score: *score, ReasonCodes: reasons, Rank: int(row.CandidateRank)})
	}
	return record, nil
}

func validateImportMatches(version string, matches []importing.Match) error {
	if version == "" {
		return &importing.DomainError{Code: importing.CodeStateConflict}
	}
	seenPOIs := make(map[uuid.UUID]struct{}, len(matches))
	for index, match := range matches {
		if match.POIID == uuid.Nil || match.MatcherVersion != version || match.Rank != index+1 || math.IsNaN(match.Score) || math.IsInf(match.Score, 0) || match.Score < 0 || match.Score > 1 || len(match.ReasonCodes) == 0 {
			return &importing.DomainError{Code: importing.CodeStateConflict}
		}
		if _, exists := seenPOIs[match.POIID]; exists {
			return &importing.DomainError{Code: importing.CodeStateConflict}
		}
		seenPOIs[match.POIID] = struct{}{}
		for _, reason := range match.ReasonCodes {
			switch reason {
			case importing.ReasonNameExact, importing.ReasonPhoneExact, importing.ReasonAddressExact, importing.ReasonCoordinateNear:
			default:
				return &importing.DomainError{Code: importing.CodeStateConflict}
			}
		}
	}
	return nil
}

func importMatchID(recordID uuid.UUID, matcherVersion string, poiID uuid.UUID) uuid.UUID {
	key := importMatchIdentityPrefix + recordID.String() + ":" + matcherVersion + ":" + poiID.String()
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte(key))
}

func pgMatchScore(score float64) (pgtype.Numeric, error) {
	var result pgtype.Numeric
	if err := result.Scan(strconv.FormatFloat(score, 'f', 6, 64)); err != nil {
		return pgtype.Numeric{}, err
	}
	return result, nil
}

type controlledImportPayload struct {
	Reviewed struct {
		CityID   uuid.UUID     `json:"cityId"`
		Location *poi.GeoPoint `json:"location"`
	} `json:"reviewed"`
	PrivateEvidence struct {
		CommentReferenceCount int `json:"commentReferenceCount"`
	} `json:"privateEvidence"`
}

func importRecord(value dbgen.ContentPoiImportRecord) (importing.Record, error) {
	var payload controlledImportPayload
	if len(value.RawPayload) != 0 {
		if err := json.Unmarshal(value.RawPayload, &payload); err != nil {
			return importing.Record{}, fmt.Errorf("decode controlled import record")
		}
	}
	price, err := moneyValue(value.ParsedPriceCny)
	if err != nil {
		return importing.Record{}, fmt.Errorf("decode controlled import price")
	}
	var periods []poi.OpeningPeriodInput
	if len(value.ParsedOpeningPeriods) != 0 {
		if err := json.Unmarshal(value.ParsedOpeningPeriods, &periods); err != nil {
			return importing.Record{}, fmt.Errorf("decode controlled import opening periods")
		}
	}
	record := importing.Record{
		ID: uuidValue(value.ID), BatchID: uuidValue(value.BatchID), RowNumber: int(value.RowNumber),
		Status: importing.RecordStatus(value.Status), Version: value.Version, QualityCodes: append([]string(nil), value.QualityCodes...),
		Canonical: importing.ReviewedFields{
			CityID: payload.Reviewed.CityID, Category: poi.Category(textValue(value.ParsedPoiCategory)),
			Name: textValue(value.RawName), NormalizedName: textValue(value.NormalizedName),
			Address: textValue(value.RawAddress), NormalizedAddress: textValue(value.NormalizedAddress),
			Phone: textPointer(value.NormalizedPhone), PriceCNY: price,
			Location: payload.Reviewed.Location, OpeningPeriods: periods,
		},
		PrivateEvidence: importing.PrivateEvidence{
			ExternalRating: textValue(value.RawRating), ExternalRanking: textValue(value.RawRanking),
			ExternalReviewCount:   textValue(value.RawReviewCount),
			CommentReferenceCount: payload.PrivateEvidence.CommentReferenceCount,
		},
		FinalDecision: importing.Decision(textValue(value.FinalDecision)),
		LinkedPOIID:   uuidPointer(value.LinkedPoiID), DecidedBy: uuidPointer(value.DecidedByID),
	}
	if value.DecidedAt.Valid {
		at := value.DecidedAt.Time
		record.DecidedAt = &at
	}
	return record, nil
}

func importBatch(value dbgen.ContentPoiImportBatch) importing.Batch {
	batch := importing.Batch{
		ID: uuidValue(value.ID), SourceBatchID: uuidPointer(value.SourceBatchID),
		StorageKey: value.StorageKey, FileSHA256: value.FileSha256, Filename: value.OriginalFilename,
		ContentType: value.MimeType, Size: value.FileSize, ParserVersion: value.ParserVersion,
		NormalizerVersion: value.NormalizerVersion, MatcherVersion: value.MatcherVersion,
		Scope: textValue(value.ScopeCity), SourceTimezone: value.SourceTimezone,
		Status: importing.BatchStatus(value.Status), Version: value.Version,
		TotalRecords: int(value.TotalRecords), ValidRecords: int(value.ValidRecords),
		PendingReviewRecords: int(value.PendingReviewRecords), IgnoredRecords: int(value.IgnoredRecords), FailedRecords: int(value.FailedRecords),
		ErrorCode:  textPointer(value.ErrorCode),
		UploadedBy: poi.Actor{ID: uuidValue(value.UploadedByID)}, CreatedAt: value.CreatedAt.Time, UpdatedAt: value.UpdatedAt.Time,
	}
	if value.CompletedAt.Valid {
		completedAt := value.CompletedAt.Time
		batch.CompletedAt = &completedAt
	}
	return batch
}

func importNotFound() error { return &importing.DomainError{Code: importing.CodeNotFound} }

func pgOptionalText(value string) pgtype.Text {
	if value == "" {
		return pgtype.Text{}
	}
	return pgText(value)
}

func pgRecordStatus(value *importing.RecordStatus) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}
	return pgText(string(*value))
}
