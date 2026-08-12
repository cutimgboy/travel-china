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
		publicPOIRowFacts{cityNames: row.CityNames, categoryReference: row.CategoryReference, facilities: row.Facilities, mediaAssets: row.MediaAssets},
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
			publicPOIRowFacts{cityNames: row.CityNames, categoryReference: row.CategoryReference, facilities: row.Facilities, mediaAssets: row.MediaAssets},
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
	facts publicPOIRowFacts,
) (poi.PublicPOI, error) {
	if !publicationID.Valid || uuidValue(publicationID) == uuid.Nil || !poiID.Valid || !cityID.Valid || publicationNumber < 1 || schemaVersion != poi.SnapshotSchemaVersion {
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
	enriched, err := decodePublicPOIRowFacts(uuidValue(cityID), facts)
	if err != nil {
		return poi.PublicPOI{}, err
	}
	if typedCategory != poi.CategoryEmbassy && enriched.categoryReference == nil {
		return poi.PublicPOI{}, fmt.Errorf("missing public category reference")
	}
	return poi.PublicPOI{
		POIID: id, PublicationID: uuidValue(publicationID),
		PublicationNumber: publicationNumber, Snapshot: snapshot,
		City: enriched.city, CategoryReference: enriched.categoryReference,
		Facilities: enriched.facilities, MediaAssets: enriched.mediaAssets,
	}, nil
}

type publicPOIRowFacts struct {
	cityNames         []byte
	categoryReference []byte
	facilities        any
	mediaAssets       any
}

type decodedPublicPOIRowFacts struct {
	city              poi.PublicCityReference
	categoryReference *poi.PublicNamedReference
	facilities        []poi.PublicNamedReference
	mediaAssets       map[uuid.UUID]poi.PublicMediaAsset
}

type publicNamedReferenceJSON struct {
	ID    uuid.UUID             `json:"id"`
	Code  string                `json:"code"`
	Names map[poi.Locale]string `json:"names"`
}

type publicMediaAssetJSON struct {
	ID         uuid.UUID `json:"id"`
	StorageKey string    `json:"storageKey"`
	MIMEType   string    `json:"mimeType"`
	Width      *int32    `json:"width"`
	Height     *int32    `json:"height"`
}

func decodePublicPOIRowFacts(cityID uuid.UUID, facts publicPOIRowFacts) (decodedPublicPOIRowFacts, error) {
	if cityID == uuid.Nil {
		return decodedPublicPOIRowFacts{}, fmt.Errorf("invalid public city ID")
	}
	var cityNames map[poi.Locale]string
	if err := json.Unmarshal(facts.cityNames, &cityNames); err != nil {
		return decodedPublicPOIRowFacts{}, fmt.Errorf("decode public city names: %w", err)
	}
	if cityNames["en"] == "" {
		return decodedPublicPOIRowFacts{}, fmt.Errorf("missing published English city name")
	}
	result := decodedPublicPOIRowFacts{
		city:        poi.PublicCityReference{ID: cityID, Names: cityNames},
		mediaAssets: make(map[uuid.UUID]poi.PublicMediaAsset),
	}
	if len(facts.categoryReference) != 0 && string(facts.categoryReference) != "null" {
		var reference publicNamedReferenceJSON
		if err := json.Unmarshal(facts.categoryReference, &reference); err != nil {
			return decodedPublicPOIRowFacts{}, fmt.Errorf("decode public category reference: %w", err)
		}
		if err := validatePublicNamedReference(reference); err != nil {
			return decodedPublicPOIRowFacts{}, err
		}
		result.categoryReference = &poi.PublicNamedReference{ID: reference.ID, Code: reference.Code, Names: reference.Names}
	}
	var facilities []publicNamedReferenceJSON
	if err := unmarshalJSONValue(facts.facilities, &facilities); err != nil {
		return decodedPublicPOIRowFacts{}, fmt.Errorf("decode public facilities: %w", err)
	}
	for _, facility := range facilities {
		if err := validatePublicNamedReference(facility); err != nil {
			return decodedPublicPOIRowFacts{}, err
		}
		result.facilities = append(result.facilities, poi.PublicNamedReference{ID: facility.ID, Code: facility.Code, Names: facility.Names})
	}
	var media []publicMediaAssetJSON
	if err := unmarshalJSONValue(facts.mediaAssets, &media); err != nil {
		return decodedPublicPOIRowFacts{}, fmt.Errorf("decode public media assets: %w", err)
	}
	for _, asset := range media {
		if asset.ID == uuid.Nil || asset.StorageKey == "" || asset.MIMEType == "" {
			return decodedPublicPOIRowFacts{}, fmt.Errorf("invalid public media asset")
		}
		result.mediaAssets[asset.ID] = poi.PublicMediaAsset{ID: asset.ID, StorageKey: asset.StorageKey, MIMEType: asset.MIMEType, Width: asset.Width, Height: asset.Height}
	}
	return result, nil
}

func validatePublicNamedReference(value publicNamedReferenceJSON) error {
	if value.ID == uuid.Nil || value.Code == "" || value.Names["en"] == "" {
		return fmt.Errorf("invalid public named reference")
	}
	return nil
}

func unmarshalJSONValue(value any, target any) error {
	switch raw := value.(type) {
	case []byte:
		return json.Unmarshal(raw, target)
	case string:
		return json.Unmarshal([]byte(raw), target)
	default:
		encoded, err := json.Marshal(raw)
		if err != nil {
			return err
		}
		return json.Unmarshal(encoded, target)
	}
}
