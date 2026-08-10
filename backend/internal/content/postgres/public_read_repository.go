package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/cutimgboy/travel-china/backend/internal/content/postgres/dbgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type publicPOIStore struct {
	queries *dbgen.Queries
}

func NewPublicPOIStore(pool *pgxpool.Pool) poi.PublicPOIStore {
	return &publicPOIStore{queries: dbgen.New(pool)}
}

var _ poi.PublicPOIStore = (*publicPOIStore)(nil)

func (s *publicPOIStore) Get(ctx context.Context, id uuid.UUID) (poi.PublicPOI, error) {
	row, err := s.queries.GetPublicPOI(ctx, pgUUID(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return poi.PublicPOI{}, &poi.DomainError{Code: poi.CodeReferenceNotFound, Field: "id", Detail: id.String()}
		}
		return poi.PublicPOI{}, err
	}
	return decodePublicPOI(
		row.PublicationID, row.PoiID, row.PublicationNumber, row.SchemaVersion,
		row.SourcePoiVersion, row.CityID, row.PoiCategory, row.HasLocation,
		row.Longitude, row.Latitude, row.SortOrder, row.Snapshot,
	)
}

func (s *publicPOIStore) List(ctx context.Context, filter poi.PublicPOIFilter) (poi.PublicPOIPage, error) {
	limit := filter.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}
	var latitude, longitude, radius pgtype.Float8
	if filter.GeoRadius != nil {
		latitude = pgtype.Float8{Float64: filter.GeoRadius.Latitude, Valid: true}
		longitude = pgtype.Float8{Float64: filter.GeoRadius.Longitude, Valid: true}
		radius = pgtype.Float8{Float64: float64(filter.GeoRadius.RadiusMeters), Valid: true}
	}
	var afterSortOrder *int32
	var afterPOIID *uuid.UUID
	if filter.After != nil {
		if filter.After.SortOrder < 0 || filter.After.POIID == uuid.Nil {
			return poi.PublicPOIPage{}, &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "cursor"}
		}
		afterSortOrder = &filter.After.SortOrder
		afterPOIID = &filter.After.POIID
	}
	rows, err := s.queries.ListPublicPOIs(ctx, dbgen.ListPublicPOIsParams{
		CityID: pgUUIDPointer(filter.CityID), PoiCategory: pgTextPointer(categoryString(filter.Category)),
		CuisineID: pgUUIDPointer(filter.CuisineID), FacilityID: pgUUIDPointer(filter.FacilityID),
		Latitude: latitude, Longitude: longitude, RadiusMeters: radius,
		AfterSortOrder: pgInt4Pointer(afterSortOrder), AfterPoiID: pgUUIDPointer(afterPOIID), RowLimit: int32(limit + 1),
	})
	if err != nil {
		return poi.PublicPOIPage{}, err
	}
	page := poi.PublicPOIPage{}
	for _, row := range rows {
		value, err := decodePublicPOI(
			row.PublicationID, row.PoiID, row.PublicationNumber, row.SchemaVersion,
			row.SourcePoiVersion, row.CityID, row.PoiCategory, row.HasLocation,
			row.Longitude, row.Latitude, row.SortOrder, row.Snapshot,
		)
		if err != nil {
			return poi.PublicPOIPage{}, err
		}
		page.Items = append(page.Items, value)
	}
	if len(page.Items) > limit {
		last := page.Items[limit-1]
		page.Next = &poi.PublicPOICursor{SortOrder: rows[limit-1].SortOrder, POIID: last.POIID}
		page.Items = page.Items[:limit]
	}
	return page, nil
}

func decodePublicPOI(
	publicationID, poiID pgtype.UUID,
	publicationNumber int64,
	schemaVersion int32,
	sourcePOIVersion int64,
	cityID pgtype.UUID,
	category string,
	hasLocation bool,
	longitude, latitude float64,
	sortOrder int32,
	raw []byte,
) (poi.PublicPOI, error) {
	if !publicationID.Valid || !poiID.Valid || !cityID.Valid || publicationNumber < 1 || schemaVersion != poi.SnapshotSchemaVersion {
		return poi.PublicPOI{}, fmt.Errorf("unsupported or invalid public POI publication metadata")
	}
	typedCategory := poi.Category(category)
	var location *poi.GeoPoint
	if hasLocation {
		location = &poi.GeoPoint{Longitude: longitude, Latitude: latitude}
	}
	var snapshot poi.SnapshotV1
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return poi.PublicPOI{}, fmt.Errorf("decode public POI snapshot: %w", err)
	}
	id := uuidValue(poiID)
	if err := poi.ValidateSnapshotV1(snapshot, poi.SnapshotV1Metadata{
		POIID: id, SourcePOIVersion: sourcePOIVersion, CityID: uuidValue(cityID),
		Category: typedCategory, Location: location, SortOrder: sortOrder,
	}); err != nil {
		return poi.PublicPOI{}, fmt.Errorf("validate public POI snapshot: %w", err)
	}
	return poi.PublicPOI{
		POIID: id, PublicationID: uuidValue(publicationID),
		PublicationNumber: publicationNumber, Snapshot: snapshot,
	}, nil
}
