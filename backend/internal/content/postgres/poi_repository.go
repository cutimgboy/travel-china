package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/netip"
	"strconv"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/content/postgres/dbgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPOIService is the production construction surface. The concrete
// repository and its InTx capability remain private to this adapter package.
func NewPOIService(pool *pgxpool.Pool, newID poi.IDGenerator, now poi.Clock, metadata poi.RequestMetadataProvider) *poi.Service {
	return poi.NewService(newPOIRepository(pool), newID, now, metadata)
}

type poiRepository struct {
	pool    *pgxpool.Pool
	queries *dbgen.Queries
}

func newPOIRepository(pool *pgxpool.Pool) *poiRepository {
	return &poiRepository{pool: pool, queries: dbgen.New(pool)}
}

func (r *poiRepository) InTx(ctx context.Context, fn func(context.Context, poi.TxStore) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	store := &poiTxStore{queries: r.queries.WithTx(tx)}
	if err := fn(ctx, store); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *poiRepository) AppendAudit(ctx context.Context, entry poi.AuditEntry) error {
	return appendAudit(ctx, r.queries, entry)
}

func (r *poiRepository) FindCandidates(ctx context.Context, query poi.CandidateQuery) ([]poi.CandidateSummary, error) {
	limit := query.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := r.queries.FindPOICandidates(ctx, dbgen.FindPOICandidatesParams{
		CityID: pgUUID(query.CityID), NormalizedName: query.NormalizedName, NormalizedPhone: pgTextPointer(query.Phone), RowLimit: limit,
	})
	if err != nil {
		return nil, err
	}
	result := make([]poi.CandidateSummary, len(rows))
	for index, row := range rows {
		result[index] = poi.CandidateSummary{
			ID: uuidValue(row.ID), CityID: uuidValue(row.CityID), Category: poi.Category(row.PoiCategory),
			Version: row.Version, NormalizedName: row.NormalizedName, Phone: textPointer(row.Phone), Address: row.Address,
			Location: pointValue(row.HasLocation, row.Longitude, row.Latitude),
		}
	}
	return result, nil
}

func (r *poiRepository) GetPOI(ctx context.Context, id uuid.UUID) (poi.POI, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return poi.POI{}, err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	value, err := getPOIAggregate(ctx, r.queries.WithTx(tx), id)
	if err != nil {
		return poi.POI{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return poi.POI{}, err
	}
	return value, nil
}

func (r *poiRepository) ListDrafts(ctx context.Context, filter poi.AdminListFilter) (poi.POIPage, error) {
	limit := filter.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}
	listSort := filter.Sort
	if listSort == "" {
		listSort = poi.AdminSortOrder
	}
	var afterSortOrder *int32
	var afterUpdatedAt *time.Time
	var afterID *uuid.UUID
	if filter.After != nil {
		if listSort == poi.AdminSortUpdatedAt {
			afterUpdatedAt = &filter.After.UpdatedAt
		} else {
			afterSortOrder = &filter.After.SortOrder
		}
		afterID = &filter.After.ID
	}
	params := dbgen.ListAdminPOIIDsParams{
		CityID: pgUUIDPointer(filter.CityID), PoiCategory: pgTextPointer(categoryString(filter.Category)), Status: pgTextPointer(statusString(filter.Status)),
		Keyword: filter.Keyword, DictionaryID: pgUUIDPointer(filter.DictionaryID), FacilityID: pgUUIDPointer(filter.FacilityID), ListSort: string(listSort),
		AfterSortOrder: pgInt4Pointer(afterSortOrder), AfterUpdatedAt: pgTimePointer(afterUpdatedAt), AfterID: pgUUIDPointer(afterID), RowLimit: int32(limit + 1),
	}
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return poi.POIPage{}, err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	queries := r.queries.WithTx(tx)
	counts, err := queries.CountAdminPOIs(ctx, dbgen.CountAdminPOIsParams{
		Status: pgTextPointer(statusString(filter.Status)), CityID: pgUUIDPointer(filter.CityID), PoiCategory: pgTextPointer(categoryString(filter.Category)),
		Keyword: filter.Keyword, DictionaryID: pgUUIDPointer(filter.DictionaryID), FacilityID: pgUUIDPointer(filter.FacilityID),
	})
	if err != nil {
		return poi.POIPage{}, err
	}
	rows, err := queries.ListAdminPOIIDs(ctx, params)
	if err != nil {
		return poi.POIPage{}, err
	}
	page := poi.POIPage{
		Total: counts.Total,
		Overview: poi.AdminPOIOverview{
			All: counts.AllCount, Draft: counts.DraftCount, Online: counts.OnlineCount, Offline: counts.OfflineCount, TranslationMissing: counts.TranslationMissingCount,
		},
	}
	if len(rows) > limit {
		row := rows[limit-1]
		page.Next = &poi.AdminPOICursor{Sort: listSort, SortOrder: row.SortOrder, UpdatedAt: row.UpdatedAt.Time.UTC(), ID: uuidValue(row.ID)}
		rows = rows[:limit]
	}
	for _, row := range rows {
		value, err := getPOIAggregate(ctx, queries, uuidValue(row.ID))
		if err != nil {
			return poi.POIPage{}, err
		}
		page.Items = append(page.Items, value)
	}
	if err := tx.Commit(ctx); err != nil {
		return poi.POIPage{}, err
	}
	return page, nil
}

func (r *poiRepository) ListDictionaries(ctx context.Context, locale string, limit int, after *poi.DictionaryCursor) (poi.DictionaryPage, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	var afterKind *string
	var afterID *uuid.UUID
	if after != nil {
		kind := string(after.Kind)
		afterKind = &kind
		afterID = &after.ID
	}
	rows, err := r.queries.ListPOIDictionaries(ctx, dbgen.ListPOIDictionariesParams{Locale: locale, AfterKind: pgTextPointer(afterKind), AfterID: pgUUIDPointer(afterID), RowLimit: int32(limit + 1)})
	if err != nil {
		return poi.DictionaryPage{}, err
	}
	items := make([]poi.DictionaryEntry, len(rows))
	for i, row := range rows {
		categories := make([]poi.Category, len(row.ApplicableCategories))
		for j, category := range row.ApplicableCategories {
			categories[j] = poi.Category(category)
		}
		items[i] = poi.DictionaryEntry{ID: uuidValue(row.ID), Kind: poi.DictionaryKind(row.Kind), Code: row.Code, Name: row.Name, Active: row.Active, ApplicableCategories: categories}
	}
	page := poi.DictionaryPage{}
	if len(items) > limit {
		page.Next = &poi.DictionaryCursor{Kind: items[limit-1].Kind, ID: items[limit-1].ID}
		items = items[:limit]
	}
	page.Items = items
	return page, nil
}

func (r *poiRepository) ListEditorReferences(ctx context.Context, locale string, limit int, after *poi.EditorReferenceCursor) (poi.EditorReferencePage, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	var afterKind *string
	var afterID *uuid.UUID
	if after != nil {
		kind := string(after.Kind)
		afterKind = &kind
		afterID = &after.ID
	}
	rows, err := r.queries.ListPOIEditorReferences(ctx, dbgen.ListPOIEditorReferencesParams{Locale: locale, AfterKind: pgTextPointer(afterKind), AfterID: pgUUIDPointer(afterID), RowLimit: int32(limit + 1)})
	if err != nil {
		return poi.EditorReferencePage{}, err
	}
	items := make([]poi.EditorReference, len(rows))
	for i, row := range rows {
		items[i] = poi.EditorReference{ID: uuidValue(row.ID), Kind: poi.EditorReferenceKind(row.Kind), Name: row.Name}
	}
	page := poi.EditorReferencePage{}
	if len(items) > limit {
		page.Next = &poi.EditorReferenceCursor{Kind: items[limit-1].Kind, ID: items[limit-1].ID}
		items = items[:limit]
	}
	page.Items = items
	return page, nil
}

func (r *poiRepository) ListStatusLog(ctx context.Context, id uuid.UUID, limit int, after *poi.StatusLogCursor) (poi.StatusLogPage, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	if _, err := r.GetPOI(ctx, id); err != nil {
		return poi.StatusLogPage{}, err
	}
	var afterAt *time.Time
	var afterID *uuid.UUID
	if after != nil {
		afterAt = &after.OccurredAt
		afterID = &after.ID
	}
	rows, err := r.queries.ListPOIStatusLogs(ctx, dbgen.ListPOIStatusLogsParams{PoiID: pgUUID(id), AfterOccurredAt: pgTimePointer(afterAt), AfterID: pgUUIDPointer(afterID), RowLimit: int32(limit + 1)})
	if err != nil {
		return poi.StatusLogPage{}, err
	}
	page := poi.StatusLogPage{}
	if len(rows) > limit {
		page.Next = &poi.StatusLogCursor{OccurredAt: rows[limit-1].OccurredAt.Time, ID: uuidValue(rows[limit-1].ID)}
		rows = rows[:limit]
	}
	for _, row := range rows {
		entry := poi.StatusLog{ID: uuidValue(row.ID), POIID: uuidValue(row.PoiID), ActorID: uuidPointer(row.ActorID), ActorName: textValue(row.ActorName), Action: poi.StatusAction(row.Action), BeforeVersion: int8Value(row.BeforeVersion), AfterVersion: int8Value(row.AfterVersion), BeforeState: row.BeforeState, AfterState: row.AfterState, Note: textValue(row.Note), RequestID: row.RequestID, OccurredAt: row.OccurredAt.Time}
		if clientIP, ok := row.ClientIp.(string); ok && clientIP != "" {
			entry.ClientIP, _ = netip.ParseAddr(clientIP)
		}
		page.Items = append(page.Items, entry)
	}
	return page, nil
}

func categoryString(v *poi.Category) *string {
	if v == nil {
		return nil
	}
	s := string(*v)
	return &s
}
func statusString(v *poi.Status) *string {
	if v == nil {
		return nil
	}
	s := string(*v)
	return &s
}
func int8Value(v pgtype.Int8) int64 {
	if !v.Valid {
		return 0
	}
	return v.Int64
}
func optionalTextValue(v pgtype.Text) string {
	if !v.Valid {
		return ""
	}
	return v.String
}

func (r *poiRepository) CurrentComparableFields(ctx context.Context, id uuid.UUID) (poi.ComparableFields, error) {
	value, err := r.GetPOI(ctx, id)
	if err != nil {
		return poi.ComparableFields{}, err
	}
	return poi.ComparableFieldsFromPOI(value), nil
}

type poiTxStore struct {
	queries *dbgen.Queries
}

func (s *poiTxStore) LockCity(ctx context.Context, id uuid.UUID) (poi.ReferenceState, error) {
	row, err := s.queries.LockCity(ctx, pgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return poi.ReferenceState{}, nil
	}
	if err != nil {
		return poi.ReferenceState{}, err
	}
	return poi.ReferenceState{Exists: row.ID.Valid, Deleted: row.Deleted, Status: row.Status}, nil
}

func (s *poiTxStore) LockDictionary(ctx context.Context, kind poi.DictionaryKind, id uuid.UUID) (poi.DictionaryRef, error) {
	switch kind {
	case poi.DictionaryType:
		row, err := s.queries.LockPOIType(ctx, pgUUID(id))
		if errors.Is(err, pgx.ErrNoRows) {
			return s.findDictionaryKind(ctx, id)
		}
		if err != nil {
			return poi.DictionaryRef{}, err
		}
		return poi.DictionaryRef{ID: uuidValue(row.ID), Kind: kind, Category: poi.Category(row.PoiCategory), Active: row.Status == "active", PublicationReady: row.PublicationReady}, nil
	case poi.DictionaryCuisine:
		row, err := s.queries.LockCuisine(ctx, pgUUID(id))
		return s.dictionaryRef(ctx, id, row.ID, row.Status, row.PublicationReady, kind, err)
	case poi.DictionaryShoppingType:
		row, err := s.queries.LockShoppingType(ctx, pgUUID(id))
		return s.dictionaryRef(ctx, id, row.ID, row.Status, row.PublicationReady, kind, err)
	case poi.DictionaryExperienceCategory:
		row, err := s.queries.LockExperienceCategory(ctx, pgUUID(id))
		return s.dictionaryRef(ctx, id, row.ID, row.Status, row.PublicationReady, kind, err)
	case poi.DictionaryFacility:
		row, err := s.queries.LockFacility(ctx, pgUUID(id))
		return s.dictionaryRef(ctx, id, row.ID, row.Status, row.PublicationReady, kind, err)
	default:
		return poi.DictionaryRef{}, &poi.DomainError{Code: poi.CodeDictionaryKindMismatch, Field: "dictionaryKind", Detail: string(kind)}
	}
}

func (s *poiTxStore) dictionaryRef(ctx context.Context, requestedID uuid.UUID, id pgtype.UUID, status string, publicationReady bool, kind poi.DictionaryKind, err error) (poi.DictionaryRef, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return s.findDictionaryKind(ctx, requestedID)
	}
	if err != nil {
		return poi.DictionaryRef{}, err
	}
	return poi.DictionaryRef{ID: uuidValue(id), Kind: kind, Active: status == "active", PublicationReady: publicationReady}, nil
}

func (s *poiTxStore) findDictionaryKind(ctx context.Context, id uuid.UUID) (poi.DictionaryRef, error) {
	kind, err := s.queries.FindDictionaryKind(ctx, pgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return poi.DictionaryRef{}, nil
	}
	if err != nil {
		return poi.DictionaryRef{}, err
	}
	return poi.DictionaryRef{ID: id, Kind: poi.DictionaryKind(kind), Active: true}, nil
}

func (s *poiTxStore) LockMedia(ctx context.Context, id uuid.UUID) (poi.MediaReferenceState, error) {
	row, err := s.queries.LockMedia(ctx, pgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return poi.MediaReferenceState{}, nil
	}
	if err != nil {
		return poi.MediaReferenceState{}, err
	}
	return poi.MediaReferenceState{
		Exists: row.ID.Valid, Deleted: row.Deleted, RightsStatus: row.RightsStatus,
		PublicationStatus: row.PublicationStatus, ProcessingStatus: row.ProcessingStatus,
	}, nil
}

func (s *poiTxStore) GetPOI(ctx context.Context, id uuid.UUID) (poi.POI, error) {
	return getPOIAggregate(ctx, s.queries, id)
}

func (s *poiTxStore) LockPOIForPublication(ctx context.Context, id uuid.UUID) (poi.POI, error) {
	if _, err := s.queries.LockPOIRootForPublication(ctx, pgUUID(id)); errors.Is(err, pgx.ErrNoRows) {
		return poi.POI{}, &poi.DomainError{Code: poi.CodeReferenceNotFound, Field: "id", Detail: id.String()}
	} else if err != nil {
		return poi.POI{}, err
	}
	return getPOIAggregate(ctx, s.queries, id)
}

func (s *poiTxStore) FindPublicationByID(ctx context.Context, id uuid.UUID) (poi.Publication, error) {
	row, err := s.queries.FindPOIPublicationByID(ctx, pgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return poi.Publication{}, &poi.DomainError{Code: poi.CodeReferenceNotFound, Field: "currentPublicationId", Detail: id.String()}
	}
	if err != nil {
		return poi.Publication{}, err
	}
	return publicationFromValues(
		row.ID, row.PoiID, row.PublicationNumber, row.SourcePoiVersion, row.SchemaVersion,
		row.PublicationStatus, row.CityID, row.PoiCategory, row.HasLocation, row.Longitude,
		row.Latitude, row.SortOrder, row.Snapshot, row.PublishedByID, row.RequestID,
		row.IdempotencyKey, row.PublishedAt,
	)
}

func (s *poiTxStore) FindPublicationByIdempotencyKey(ctx context.Context, key string) (poi.Publication, bool, error) {
	row, err := s.queries.FindPOIPublicationByIdempotencyKey(ctx, pgText(key))
	if errors.Is(err, pgx.ErrNoRows) {
		return poi.Publication{}, false, nil
	}
	if err != nil {
		return poi.Publication{}, false, err
	}
	value, err := publicationFromValues(
		row.ID, row.PoiID, row.PublicationNumber, row.SourcePoiVersion, row.SchemaVersion,
		row.PublicationStatus, row.CityID, row.PoiCategory, row.HasLocation, row.Longitude,
		row.Latitude, row.SortOrder, row.Snapshot, row.PublishedByID, row.RequestID,
		textValue(row.IdempotencyKey), row.PublishedAt,
	)
	return value, err == nil, err
}

func (s *poiTxStore) NextPublicationNumber(ctx context.Context, poiID uuid.UUID) (int64, error) {
	return s.queries.NextPOIPublicationNumber(ctx, pgUUID(poiID))
}

func (s *poiTxStore) InsertPublication(ctx context.Context, publication poi.Publication) error {
	snapshot, err := publication.MarshalSnapshot()
	if err != nil {
		return err
	}
	longitude, latitude := pgPoint(publication.Location)
	err = s.queries.InsertPOIPublication(ctx, dbgen.InsertPOIPublicationParams{
		ID: pgUUID(publication.ID), PoiID: pgUUID(publication.POIID),
		PublicationNumber: publication.PublicationNumber, SourcePoiVersion: publication.SourcePOIVersion,
		SchemaVersion: int32(publication.SchemaVersion), PublicationStatus: string(publication.Status),
		CityID: pgUUID(publication.CityID), PoiCategory: string(publication.Category),
		Longitude: longitude, Latitude: latitude, SortOrder: publication.SortOrder,
		Snapshot: snapshot, PublishedByID: pgUUID(publication.PublishedByID),
		RequestID: publication.RequestID, IdempotencyKey: pgText(publication.IdempotencyKey), PublishedAt: pgTime(publication.PublishedAt),
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "poi_publication_versions_idempotency_key_uidx" {
		return &poi.DomainError{Code: poi.CodeIdempotencyConflict, Field: "idempotencyKey", Detail: publication.IdempotencyKey}
	}
	return err
}

func publicationFromValues(
	id, poiID pgtype.UUID, number, sourceVersion int64, schemaVersion int32,
	status string, cityID pgtype.UUID, category string, hasLocation bool, longitude, latitude float64,
	sortOrder int32, snapshotJSON []byte, publishedByID pgtype.UUID, requestID, idempotencyKey string,
	publishedAt pgtype.Timestamptz,
) (poi.Publication, error) {
	if int(schemaVersion) != poi.SnapshotSchemaVersion {
		return poi.Publication{}, fmt.Errorf("unsupported POI publication schema version %d", schemaVersion)
	}
	var snapshot poi.SnapshotV1
	if err := json.Unmarshal(snapshotJSON, &snapshot); err != nil {
		return poi.Publication{}, fmt.Errorf("decode POI publication snapshot: %w", err)
	}
	if snapshot.SchemaVersion != int(schemaVersion) {
		return poi.Publication{}, fmt.Errorf("POI publication schema mismatch: row=%d snapshot=%d", schemaVersion, snapshot.SchemaVersion)
	}
	return poi.Publication{
		ID: uuidValue(id), POIID: uuidValue(poiID), PublicationNumber: number,
		SourcePOIVersion: sourceVersion, SchemaVersion: int(schemaVersion), Status: poi.PublicationStatus(status),
		CityID: uuidValue(cityID), Category: poi.Category(category),
		Location: pointValue(hasLocation, longitude, latitude), SortOrder: sortOrder, Snapshot: snapshot,
		PublishedByID: uuidValue(publishedByID), RequestID: requestID,
		IdempotencyKey: idempotencyKey, PublishedAt: publishedAt.Time.UTC(),
	}, nil
}

func getPOIAggregate(ctx context.Context, queries *dbgen.Queries, id uuid.UUID) (poi.POI, error) {
	row, err := queries.GetPOI(ctx, pgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return poi.POI{}, &poi.DomainError{Code: poi.CodeReferenceNotFound, Field: "id", Detail: id.String()}
	}
	if err != nil {
		return poi.POI{}, err
	}
	value, err := poiFromRow(row)
	if err != nil {
		return poi.POI{}, err
	}
	translationRows, err := queries.ListPOITranslations(ctx, pgUUID(id))
	if err != nil {
		return poi.POI{}, err
	}
	value.Translations = make([]poi.Translation, len(translationRows))
	for index, relation := range translationRows {
		value.Translations[index] = poi.Translation{
			ID: uuidValue(relation.ID), POIID: uuidValue(relation.PoiID), Locale: relation.Locale,
			FieldCode: relation.FieldCode, Content: relation.Content, SourceKind: relation.SourceKind,
			TranslationStatus: relation.TranslationStatus, IsManuallyEdited: relation.IsManuallyEdited,
			Version: relation.Version, CreatedByID: uuidPointer(relation.CreatedByID), UpdatedByID: uuidPointer(relation.UpdatedByID),
			CreatedAt: relation.CreatedAt.Time, UpdatedAt: relation.UpdatedAt.Time,
		}
	}
	openingRows, err := queries.ListPOIOpeningPeriods(ctx, pgUUID(id))
	if err != nil {
		return poi.POI{}, err
	}
	value.OpeningPeriods = make([]poi.OpeningPeriod, len(openingRows))
	for index, relation := range openingRows {
		value.OpeningPeriods[index] = poi.OpeningPeriod{
			ID: uuidValue(relation.ID), POIID: uuidValue(relation.PoiID), Weekday: relation.Weekday,
			PeriodOrder: relation.PeriodOrder, OpensAt: timeOfDayValue(relation.OpensAt), ClosesAt: timeOfDayValue(relation.ClosesAt),
			CrossesMidnight: relation.CrossesMidnight, ValidFrom: datePointer(relation.ValidFrom), ValidUntil: datePointer(relation.ValidUntil),
			CreatedByID: uuidPointer(relation.CreatedByID), UpdatedByID: uuidPointer(relation.UpdatedByID),
			CreatedAt: relation.CreatedAt.Time, UpdatedAt: relation.UpdatedAt.Time,
		}
	}
	mediaRows, err := queries.ListPOIMedia(ctx, pgUUID(id))
	if err != nil {
		return poi.POI{}, err
	}
	value.Media = make([]poi.MediaLink, len(mediaRows))
	mediaIndexes := make(map[uuid.UUID]int, len(mediaRows))
	for index, relation := range mediaRows {
		cropX, err := floatPointer(relation.CropFocusX)
		if err != nil {
			return poi.POI{}, err
		}
		cropY, err := floatPointer(relation.CropFocusY)
		if err != nil {
			return poi.POI{}, err
		}
		value.Media[index] = poi.MediaLink{
			ID: uuidValue(relation.ID), POIID: uuidValue(relation.PoiID), MediaAssetID: uuidValue(relation.MediaAssetID),
			Purpose: relation.Purpose, SortOrder: relation.SortOrder, CropFocusX: cropX, CropFocusY: cropY,
			CreatedByID: uuidPointer(relation.CreatedByID), CreatedAt: relation.CreatedAt.Time,
		}
		mediaIndexes[uuidValue(relation.ID)] = index
	}
	mediaTranslationRows, err := queries.ListPOIMediaTranslations(ctx, pgUUID(id))
	if err != nil {
		return poi.POI{}, err
	}
	for _, relation := range mediaTranslationRows {
		mediaIndex, exists := mediaIndexes[uuidValue(relation.PoiMediaID)]
		if !exists {
			return poi.POI{}, fmt.Errorf("media translation %s has no aggregate media relation", uuidValue(relation.ID))
		}
		value.Media[mediaIndex].Translations = append(value.Media[mediaIndex].Translations, poi.MediaTranslation{
			ID: uuidValue(relation.ID), POIMediaID: uuidValue(relation.PoiMediaID), Locale: relation.Locale,
			Title: textValue(relation.Title), AltText: relation.AltText, Version: relation.Version,
			CreatedByID: uuidPointer(relation.CreatedByID), UpdatedByID: uuidPointer(relation.UpdatedByID),
			CreatedAt: relation.CreatedAt.Time, UpdatedAt: relation.UpdatedAt.Time,
		})
	}
	facilityRows, err := queries.ListPOIFacilities(ctx, pgUUID(id))
	if err != nil {
		return poi.POI{}, err
	}
	value.Facilities = make([]poi.FacilityLink, len(facilityRows))
	for index, relation := range facilityRows {
		value.Facilities[index] = poi.FacilityLink{
			ID: uuidValue(relation.ID), POIID: uuidValue(relation.PoiID), FacilityID: uuidValue(relation.FacilityID),
			SortOrder: relation.SortOrder, CreatedByID: uuidPointer(relation.CreatedByID), CreatedAt: relation.CreatedAt.Time,
		}
	}
	embassyRow, err := queries.GetPOIEmbassy(ctx, pgUUID(id))
	if err == nil {
		value.Embassy = &poi.Embassy{
			ID: uuidValue(embassyRow.ID), POIID: uuidValue(embassyRow.PoiID), CountryCode: embassyRow.CountryCode,
			MissionType: embassyRow.MissionType, Phone: textValue(embassyRow.Phone), EmergencyPhone: textValue(embassyRow.EmergencyPhone),
			Website: textValue(embassyRow.Website), Email: textValue(embassyRow.Email), ConsularHours: textValue(embassyRow.ConsularHours),
			VisaService: embassyRow.VisaService, VisaAppointmentURL: textValue(embassyRow.VisaAppointmentUrl),
			CreatedByID: uuidPointer(embassyRow.CreatedByID), UpdatedByID: uuidPointer(embassyRow.UpdatedByID),
			CreatedAt: embassyRow.CreatedAt.Time, UpdatedAt: embassyRow.UpdatedAt.Time,
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return poi.POI{}, err
	}
	return value, nil
}

func (s *poiTxStore) CreatePOI(ctx context.Context, value poi.POI) error {
	params, err := createParams(value)
	if err != nil {
		return err
	}
	return s.queries.CreatePOI(ctx, params)
}

func (s *poiTxStore) UpdatePOI(ctx context.Context, value poi.POI, expectedVersion int64) (bool, error) {
	params, err := updateParams(value, expectedVersion)
	if err != nil {
		return false, err
	}
	count, err := s.queries.UpdatePOI(ctx, params)
	return count == 1, err
}

func (s *poiTxStore) ReplaceTranslations(ctx context.Context, poiID uuid.UUID, values []poi.Translation) error {
	if err := s.queries.DeletePOITranslations(ctx, pgUUID(poiID)); err != nil {
		return err
	}
	for _, value := range values {
		if err := s.queries.InsertPOITranslation(ctx, dbgen.InsertPOITranslationParams{
			ID: pgUUID(value.ID), PoiID: pgUUID(value.POIID), Locale: value.Locale,
			FieldCode: value.FieldCode, Content: value.Content, SourceKind: value.SourceKind,
			TranslationStatus: value.TranslationStatus, IsManuallyEdited: value.IsManuallyEdited,
			Version: value.Version, CreatedByID: pgUUIDPointer(value.CreatedByID), UpdatedByID: pgUUIDPointer(value.UpdatedByID),
			CreatedAt: pgTime(value.CreatedAt), UpdatedAt: pgTime(value.UpdatedAt),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *poiTxStore) ReplaceOpeningPeriods(ctx context.Context, poiID uuid.UUID, values []poi.OpeningPeriod) error {
	if err := s.queries.DeletePOIOpeningPeriods(ctx, pgUUID(poiID)); err != nil {
		return err
	}
	for _, value := range values {
		if err := s.queries.InsertPOIOpeningPeriod(ctx, dbgen.InsertPOIOpeningPeriodParams{
			ID: pgUUID(value.ID), PoiID: pgUUID(value.POIID), Weekday: value.Weekday, PeriodOrder: value.PeriodOrder,
			OpensAt: pgTimeOfDay(value.OpensAt), ClosesAt: pgTimeOfDay(value.ClosesAt), CrossesMidnight: value.CrossesMidnight,
			ValidFrom: pgDatePointer(value.ValidFrom), ValidUntil: pgDatePointer(value.ValidUntil),
			CreatedByID: pgUUIDPointer(value.CreatedByID), UpdatedByID: pgUUIDPointer(value.UpdatedByID),
			CreatedAt: pgTime(value.CreatedAt), UpdatedAt: pgTime(value.UpdatedAt),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *poiTxStore) ReplaceMedia(ctx context.Context, poiID uuid.UUID, values []poi.MediaLink) error {
	if err := s.queries.DeletePOIMediaTranslations(ctx, pgUUID(poiID)); err != nil {
		return err
	}
	if err := s.queries.DeletePOIMedia(ctx, pgUUID(poiID)); err != nil {
		return err
	}
	for _, value := range values {
		if err := s.queries.InsertPOIMedia(ctx, dbgen.InsertPOIMediaParams{
			ID: pgUUID(value.ID), PoiID: pgUUID(value.POIID), MediaAssetID: pgUUID(value.MediaAssetID),
			Purpose: value.Purpose, SortOrder: value.SortOrder,
			CropFocusX: numericFloat(value.CropFocusX), CropFocusY: numericFloat(value.CropFocusY),
			CreatedByID: pgUUIDPointer(value.CreatedByID), CreatedAt: pgTime(value.CreatedAt),
		}); err != nil {
			return err
		}
		for _, translation := range value.Translations {
			if err := s.queries.InsertPOIMediaTranslation(ctx, dbgen.InsertPOIMediaTranslationParams{
				ID: pgUUID(translation.ID), PoiMediaID: pgUUID(translation.POIMediaID), Locale: translation.Locale,
				Title: pgText(translation.Title), AltText: translation.AltText, Version: translation.Version,
				CreatedByID: pgUUIDPointer(translation.CreatedByID), UpdatedByID: pgUUIDPointer(translation.UpdatedByID),
				CreatedAt: pgTime(translation.CreatedAt), UpdatedAt: pgTime(translation.UpdatedAt),
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *poiTxStore) ReplaceFacilities(ctx context.Context, poiID uuid.UUID, values []poi.FacilityLink) error {
	if err := s.queries.DeletePOIFacilities(ctx, pgUUID(poiID)); err != nil {
		return err
	}
	for _, value := range values {
		if err := s.queries.InsertPOIFacility(ctx, dbgen.InsertPOIFacilityParams{
			ID: pgUUID(value.ID), PoiID: pgUUID(value.POIID), FacilityID: pgUUID(value.FacilityID),
			SortOrder: value.SortOrder, CreatedByID: pgUUIDPointer(value.CreatedByID), CreatedAt: pgTime(value.CreatedAt),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *poiTxStore) ReplaceEmbassy(ctx context.Context, poiID uuid.UUID, value *poi.Embassy) error {
	if err := s.queries.DeletePOIEmbassy(ctx, pgUUID(poiID)); err != nil {
		return err
	}
	if value == nil {
		return nil
	}
	return s.queries.InsertPOIEmbassy(ctx, dbgen.InsertPOIEmbassyParams{
		ID: pgUUID(value.ID), PoiID: pgUUID(value.POIID), CountryCode: value.CountryCode, MissionType: value.MissionType,
		Phone: pgText(value.Phone), EmergencyPhone: pgText(value.EmergencyPhone), Website: pgText(value.Website),
		Email: pgText(value.Email), ConsularHours: pgText(value.ConsularHours), VisaService: value.VisaService,
		VisaAppointmentUrl: pgText(value.VisaAppointmentURL), CreatedByID: pgUUIDPointer(value.CreatedByID),
		UpdatedByID: pgUUIDPointer(value.UpdatedByID), CreatedAt: pgTime(value.CreatedAt), UpdatedAt: pgTime(value.UpdatedAt),
	})
}

func (s *poiTxStore) AppendStatusLog(ctx context.Context, entry poi.StatusLog) error {
	return s.queries.InsertPOIStatusLog(ctx, dbgen.InsertPOIStatusLogParams{
		ID: pgUUID(entry.ID), PoiID: pgUUID(entry.POIID), ActorID: pgUUIDPointer(entry.ActorID),
		ActorName: pgText(entry.ActorName), Action: string(entry.Action),
		BeforeVersion: pgPositiveInt8(entry.BeforeVersion), AfterVersion: pgPositiveInt8(entry.AfterVersion),
		Note: pgText(entry.Note), BeforeState: entry.BeforeState, AfterState: entry.AfterState,
		RequestID: entry.RequestID, ClientIp: pgClientIP(entry.ClientIP.String(), entry.ClientIP.IsValid()), OccurredAt: pgTime(entry.OccurredAt),
	})
}

func (s *poiTxStore) AppendAudit(ctx context.Context, entry poi.AuditEntry) error {
	return appendAudit(ctx, s.queries, entry)
}

func appendAudit(ctx context.Context, queries *dbgen.Queries, entry poi.AuditEntry) error {
	return queries.InsertAuditLog(ctx, dbgen.InsertAuditLogParams{
		ID: pgUUID(entry.ID), ActorID: pgUUIDPointer(entry.ActorID), ActorName: pgText(entry.ActorName),
		Action: entry.Action, ObjectKind: entry.ObjectKind, ObjectID: pgUUID(entry.ObjectID),
		BeforeState: entry.BeforeState, AfterState: entry.AfterState, RequestID: entry.RequestID,
		ClientIp: pgClientIP(entry.ClientIP.String(), entry.ClientIP.IsValid()), OccurredAt: pgTime(entry.OccurredAt),
	})
}

func (s *poiTxStore) EnqueueOutbox(ctx context.Context, event poi.OutboxEvent) error {
	payloadValue := map[string]any{"version": event.Version}
	if event.PublicationID != nil {
		payloadValue["publicationId"] = *event.PublicationID
	}
	if event.PublicationNumber != nil {
		payloadValue["publicationNumber"] = *event.PublicationNumber
	}
	if event.PublicationStatus != nil {
		payloadValue["status"] = *event.PublicationStatus
	}
	if event.SchemaVersion != nil {
		payloadValue["schemaVersion"] = *event.SchemaVersion
	}
	if event.SourcePOIVersion != nil {
		payloadValue["sourcePoiVersion"] = *event.SourcePOIVersion
	}
	payload, err := json.Marshal(payloadValue)
	if err != nil {
		return err
	}
	return s.queries.InsertOutboxEvent(ctx, dbgen.InsertOutboxEventParams{
		ID: pgUUID(event.ID), EventKind: event.Kind, AggregateKind: "poi",
		AggregateID: pgUUID(event.AggregateID), Payload: payload, OccurredAt: pgTime(event.OccurredAt),
	})
}

func createParams(value poi.POI) (dbgen.CreatePOIParams, error) {
	price, err := numericMoney(value.PriceCNY)
	if err != nil {
		return dbgen.CreatePOIParams{}, err
	}
	longitude, latitude := pgPoint(value.Location)
	return dbgen.CreatePOIParams{
		ID: pgUUID(value.ID), CityID: pgUUID(value.CityID), PoiCategory: string(value.Category),
		Status: string(value.Status), Version: value.Version, Longitude: longitude, Latitude: latitude,
		Phone: pgTextPointer(value.Phone), PhoneNormalized: pgTextPointer(value.PhoneNormalized),
		PriceCny: price, PriceRange: pgInt2(value.PriceRange), Rating: numericScaled(int64(value.RatingTenths), 1),
		ReviewCount: value.ReviewCount, SortOrder: value.SortOrder, SubTypeID: pgUUIDPointer(value.SubTypeID),
		CuisineID: pgUUIDPointer(value.CuisineID), ShoppingTypeID: pgUUIDPointer(value.ShoppingID),
		ExperienceCategoryID: pgUUIDPointer(value.ExperienceID), IsHalal: pgBool(value.IsHalal),
		IsVegetarian: pgBool(value.IsVegetarian), RecommendedDurationMinutes: pgInt4(value.RecommendedDurationMinutes),
		RepresentativeBrands: value.RepresentativeBrands, HasDiningArea: pgBool(value.HasDiningArea),
		HasParking: pgBool(value.HasParking), DurationMinutes: pgInt4(value.DurationMinutes),
		CurrentPublicationID: pgUUIDPointer(value.CurrentPublicationID), CreatedByID: pgUUIDPointer(value.CreatedByID),
		UpdatedByID: pgUUIDPointer(value.UpdatedByID), DeletedByID: pgUUIDPointer(value.DeletedByID),
		CreatedAt: pgTime(value.CreatedAt), UpdatedAt: pgTime(value.UpdatedAt), DeletedAt: pgTimePointer(value.DeletedAt),
	}, nil
}

func updateParams(value poi.POI, expectedVersion int64) (dbgen.UpdatePOIParams, error) {
	price, err := numericMoney(value.PriceCNY)
	if err != nil {
		return dbgen.UpdatePOIParams{}, err
	}
	longitude, latitude := pgPoint(value.Location)
	return dbgen.UpdatePOIParams{
		CityID: pgUUID(value.CityID), PoiCategory: string(value.Category), Status: string(value.Status),
		Longitude: longitude, Latitude: latitude, PriceCny: price, PriceRange: pgInt2(value.PriceRange),
		Phone: pgTextPointer(value.Phone), PhoneNormalized: pgTextPointer(value.PhoneNormalized),
		SortOrder: value.SortOrder, SubTypeID: pgUUIDPointer(value.SubTypeID), CuisineID: pgUUIDPointer(value.CuisineID),
		ShoppingTypeID: pgUUIDPointer(value.ShoppingID), ExperienceCategoryID: pgUUIDPointer(value.ExperienceID),
		IsHalal: pgBool(value.IsHalal), IsVegetarian: pgBool(value.IsVegetarian),
		RecommendedDurationMinutes: pgInt4(value.RecommendedDurationMinutes), RepresentativeBrands: value.RepresentativeBrands,
		HasDiningArea: pgBool(value.HasDiningArea), HasParking: pgBool(value.HasParking), DurationMinutes: pgInt4(value.DurationMinutes),
		CurrentPublicationID: pgUUIDPointer(value.CurrentPublicationID), UpdatedByID: pgUUIDPointer(value.UpdatedByID),
		DeletedByID: pgUUIDPointer(value.DeletedByID), UpdatedAt: pgTime(value.UpdatedAt), DeletedAt: pgTimePointer(value.DeletedAt),
		ID: pgUUID(value.ID), ExpectedVersion: expectedVersion,
	}, nil
}

func poiFromRow(row dbgen.GetPOIRow) (poi.POI, error) {
	price, err := moneyValue(row.PriceCny)
	if err != nil {
		return poi.POI{}, err
	}
	rating, err := scaledInt(row.Rating, 1)
	if err != nil {
		return poi.POI{}, err
	}
	return poi.POI{
		ID: uuidValue(row.ID), CityID: uuidValue(row.CityID), Category: poi.Category(row.PoiCategory),
		Status: poi.Status(row.Status), Version: row.Version,
		Location: pointValue(row.HasLocation, row.Longitude, row.Latitude), Phone: textPointer(row.Phone), PhoneNormalized: textPointer(row.PhoneNormalized), PriceCNY: price,
		PriceRange: int16Value(row.PriceRange), RatingTenths: int16(rating), ReviewCount: row.ReviewCount,
		SortOrder: row.SortOrder, SubTypeID: uuidPointer(row.SubTypeID), CuisineID: uuidPointer(row.CuisineID),
		ShoppingID: uuidPointer(row.ShoppingTypeID), ExperienceID: uuidPointer(row.ExperienceCategoryID),
		IsHalal: boolValue(row.IsHalal), IsVegetarian: boolValue(row.IsVegetarian),
		RecommendedDurationMinutes: int32Value(row.RecommendedDurationMinutes),
		RepresentativeBrands:       row.RepresentativeBrands, HasDiningArea: boolValue(row.HasDiningArea),
		HasParking: boolValue(row.HasParking), DurationMinutes: int32Value(row.DurationMinutes),
		CurrentPublicationID: uuidPointer(row.CurrentPublicationID), CreatedByID: uuidPointer(row.CreatedByID),
		UpdatedByID: uuidPointer(row.UpdatedByID), DeletedByID: uuidPointer(row.DeletedByID),
		CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time, DeletedAt: timePointer(row.DeletedAt),
	}, nil
}

func pgUUID(value uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: value, Valid: true} }

func pgUUIDPointer(value *uuid.UUID) pgtype.UUID {
	if value == nil {
		return pgtype.UUID{}
	}
	return pgUUID(*value)
}

func uuidValue(value pgtype.UUID) uuid.UUID { return uuid.UUID(value.Bytes) }

func uuidPointer(value pgtype.UUID) *uuid.UUID {
	if !value.Valid {
		return nil
	}
	result := uuidValue(value)
	return &result
}

func pgPoint(value *poi.GeoPoint) (pgtype.Float8, pgtype.Float8) {
	if value == nil {
		return pgtype.Float8{}, pgtype.Float8{}
	}
	return pgtype.Float8{Float64: value.Longitude, Valid: true}, pgtype.Float8{Float64: value.Latitude, Valid: true}
}

func pointValue(valid bool, longitude, latitude float64) *poi.GeoPoint {
	if !valid {
		return nil
	}
	return &poi.GeoPoint{Longitude: longitude, Latitude: latitude}
}

func pgInt2(value *int16) pgtype.Int2 {
	if value == nil {
		return pgtype.Int2{}
	}
	return pgtype.Int2{Int16: *value, Valid: true}
}

func pgInt4(value *int32) pgtype.Int4 {
	if value == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: *value, Valid: true}
}

func int16Value(value pgtype.Int2) *int16 {
	if !value.Valid {
		return nil
	}
	result := value.Int16
	return &result
}

func int32Value(value pgtype.Int4) *int32 {
	if !value.Valid {
		return nil
	}
	result := value.Int32
	return &result
}

func pgBool(value *bool) pgtype.Bool {
	if value == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *value, Valid: true}
}

func boolValue(value pgtype.Bool) *bool {
	if !value.Valid {
		return nil
	}
	result := value.Bool
	return &result
}

func pgTime(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value.UTC(), Valid: true}
}

func pgTimePointer(value *time.Time) pgtype.Timestamptz {
	if value == nil {
		return pgtype.Timestamptz{}
	}
	return pgTime(*value)
}

func timePointer(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	result := value.Time
	return &result
}

func pgTimeOfDay(value time.Time) pgtype.Time {
	microseconds := int64(value.Hour())*int64(time.Hour/time.Microsecond) +
		int64(value.Minute())*int64(time.Minute/time.Microsecond) +
		int64(value.Second())*int64(time.Second/time.Microsecond) +
		int64(value.Nanosecond()/int(time.Microsecond))
	return pgtype.Time{Microseconds: microseconds, Valid: true}
}

func timeOfDayValue(value pgtype.Time) time.Time {
	if !value.Valid {
		return time.Time{}
	}
	return time.Date(0, time.January, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(value.Microseconds) * time.Microsecond)
}

func pgDatePointer(value *time.Time) pgtype.Date {
	if value == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *value, Valid: true}
}

func datePointer(value pgtype.Date) *time.Time {
	if !value.Valid {
		return nil
	}
	result := value.Time
	return &result
}

func pgText(value string) pgtype.Text {
	if value == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: value, Valid: true}
}

func pgTextPointer(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *value, Valid: true}
}

func pgInt4Pointer(value *int32) pgtype.Int4 {
	if value == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: *value, Valid: true}
}

func pgClientIP(value string, valid bool) pgtype.Text {
	if !valid {
		return pgtype.Text{}
	}
	return pgText(value)
}

func textValue(value pgtype.Text) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func textPointer(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	result := value.String
	return &result
}

func pgPositiveInt8(value int64) pgtype.Int8 {
	if value <= 0 {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: value, Valid: true}
}

func numericMoney(value *poi.MoneyCNY) (pgtype.Numeric, error) {
	if value == nil {
		return pgtype.Numeric{}, nil
	}
	return numericScaled(int64(*value), 2), nil
}

func numericScaled(value int64, scale int32) pgtype.Numeric {
	return pgtype.Numeric{Int: big.NewInt(value), Exp: -scale, Valid: true}
}

func numericFloat(value *float64) pgtype.Numeric {
	if value == nil {
		return pgtype.Numeric{}
	}
	var result pgtype.Numeric
	if err := result.Scan(strconv.FormatFloat(*value, 'f', 4, 64)); err != nil {
		return pgtype.Numeric{}
	}
	return result
}

func floatPointer(value pgtype.Numeric) (*float64, error) {
	if !value.Valid {
		return nil, nil
	}
	converted, err := value.Float64Value()
	if err != nil {
		return nil, err
	}
	if !converted.Valid {
		return nil, nil
	}
	return &converted.Float64, nil
}

func moneyValue(value pgtype.Numeric) (*poi.MoneyCNY, error) {
	if !value.Valid {
		return nil, nil
	}
	result, err := scaledInt(value, 2)
	if err != nil {
		return nil, err
	}
	money := poi.MoneyCNY(result)
	return &money, nil
}

func scaledInt(value pgtype.Numeric, scale int32) (int64, error) {
	if !value.Valid || value.Int == nil || value.NaN || value.InfinityModifier != pgtype.Finite {
		return 0, fmt.Errorf("invalid finite numeric value")
	}
	result := new(big.Int).Set(value.Int)
	delta := value.Exp + scale
	if delta > 0 {
		result.Mul(result, pow10(delta))
	} else if delta < 0 {
		divisor := pow10(-delta)
		quotient, remainder := new(big.Int), new(big.Int)
		quotient.QuoRem(result, divisor, remainder)
		if remainder.Sign() != 0 {
			return 0, fmt.Errorf("numeric has more than %d fractional digits", scale)
		}
		result = quotient
	}
	if !result.IsInt64() {
		return 0, fmt.Errorf("numeric exceeds int64")
	}
	return result.Int64(), nil
}

func pow10(exponent int32) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(exponent)), nil)
}

// ReferenceUsageGuard is intentionally transaction-scoped. A future owning
// adapter must continue its delete in the same pgx transaction after a guard
// succeeds, so no new relationship can enter between the check and deletion.
type ReferenceUsageGuard struct {
	queries *dbgen.Queries
}

func NewReferenceUsageGuard(tx pgx.Tx) *ReferenceUsageGuard {
	return &ReferenceUsageGuard{queries: dbgen.New(tx)}
}

func (g *ReferenceUsageGuard) EnsureCityUnused(ctx context.Context, id uuid.UUID) error {
	if _, err := g.queries.LockCityForDelete(ctx, pgUUID(id)); err != nil {
		return referenceGuardLockError(err, id)
	}
	count, err := g.queries.CountCityPOIReferences(ctx, pgUUID(id))
	return referenceUsageResult(err, "cityId", id, count)
}

func (g *ReferenceUsageGuard) EnsureDictionaryUnused(ctx context.Context, kind poi.DictionaryKind, id uuid.UUID) error {
	var count int64
	var err error
	switch kind {
	case poi.DictionaryType:
		_, err = g.queries.LockPOITypeForDelete(ctx, pgUUID(id))
		if err == nil {
			count, err = g.queries.CountPOITypeReferences(ctx, pgUUID(id))
		}
	case poi.DictionaryCuisine:
		_, err = g.queries.LockCuisineForDelete(ctx, pgUUID(id))
		if err == nil {
			count, err = g.queries.CountCuisineReferences(ctx, pgUUID(id))
		}
	case poi.DictionaryShoppingType:
		_, err = g.queries.LockShoppingTypeForDelete(ctx, pgUUID(id))
		if err == nil {
			count, err = g.queries.CountShoppingTypeReferences(ctx, pgUUID(id))
		}
	case poi.DictionaryExperienceCategory:
		_, err = g.queries.LockExperienceCategoryForDelete(ctx, pgUUID(id))
		if err == nil {
			count, err = g.queries.CountExperienceCategoryReferences(ctx, pgUUID(id))
		}
	case poi.DictionaryFacility:
		_, err = g.queries.LockFacilityForDelete(ctx, pgUUID(id))
		if err == nil {
			count, err = g.queries.CountFacilityReferences(ctx, pgUUID(id))
		}
	default:
		return &poi.DomainError{Code: poi.CodeDictionaryKindMismatch, Field: "dictionaryKind", Detail: string(kind)}
	}
	if err != nil {
		return referenceGuardLockError(err, id)
	}
	return referenceUsageResult(nil, "dictionaryId", id, count)
}

func (g *ReferenceUsageGuard) EnsureMediaUnused(ctx context.Context, id uuid.UUID) error {
	if _, err := g.queries.LockMediaForDelete(ctx, pgUUID(id)); err != nil {
		return referenceGuardLockError(err, id)
	}
	count, err := g.queries.CountMediaReferences(ctx, pgUUID(id))
	return referenceUsageResult(err, "mediaAssetId", id, count)
}

func referenceGuardLockError(err error, id uuid.UUID) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return &poi.DomainError{Code: poi.CodeReferenceNotFound, Field: "id", Detail: id.String()}
	}
	return err
}

func referenceUsageResult(err error, field string, id uuid.UUID, count int64) error {
	if err != nil {
		return err
	}
	if count > 0 {
		return &poi.DomainError{Code: poi.CodeReferenceInUse, Field: field, Detail: fmt.Sprintf("id=%s references=%d", id, count)}
	}
	return nil
}
