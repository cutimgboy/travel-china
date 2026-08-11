package poi

import (
	"context"

	"github.com/google/uuid"
)

type ImportTarget interface {
	FindCandidates(ctx context.Context, query CandidateQuery) ([]CandidateSummary, error)
	CreateDraftFromImport(ctx context.Context, actor Actor, cmd ImportDraft) (POI, error)
	CurrentComparableFields(ctx context.Context, id uuid.UUID) (ComparableFields, error)
}

type CandidateQuery struct {
	CityID         uuid.UUID
	NormalizedName string
	Phone          *string
	Address        string
	Location       *GeoPoint
	Limit          int32
}

type CandidateSummary struct {
	ID             uuid.UUID
	CityID         uuid.UUID
	Category       Category
	Version        int64
	NormalizedName string
	Phone          *string
	Address        string
	Location       *GeoPoint
}

type ComparableFields struct {
	ID                   uuid.UUID
	CityID               uuid.UUID
	Category             Category
	Version              int64
	ChineseName          string
	ChineseAddress       string
	ChineseSummary       string
	Location             *GeoPoint
	PriceCNY             *MoneyCNY
	PriceRange           *int16
	Phone                *string
	OpeningPeriods       []OpeningPeriod
	SubTypeID            *uuid.UUID
	CuisineID            *uuid.UUID
	ShoppingID           *uuid.UUID
	ExperienceID         *uuid.UUID
	IsHalal              *bool
	IsVegetarian         *bool
	DurationMinutes      *int32
	RecommendedMinutes   *int32
	RepresentativeBrands []string
	HasDiningArea        *bool
	HasParking           *bool
}

// ImportDraft deliberately excludes status, derived metrics, publication
// pointers, existing POI identity and update/version fields.
type ImportDraft struct {
	// ImportRecordID gives a reviewed import record a stable POI identity. It is
	// deliberately not exposed on ordinary CreateDraft commands.
	ImportRecordID uuid.UUID
	CityID         uuid.UUID
	Category       Category
	Location       *GeoPoint
	Phone          *string
	PriceCNY       *MoneyCNY
	PriceRange     *int16
	SubTypeID      *uuid.UUID
	CuisineID      *uuid.UUID
	ShoppingID     *uuid.UUID
	ExperienceID   *uuid.UUID
	IsHalal        *bool
	IsVegetarian   *bool
	SortOrder      int32
	Translations   []TranslationInput
	OpeningPeriods []OpeningPeriodInput
}

func (s *Service) FindCandidates(ctx context.Context, query CandidateQuery) ([]CandidateSummary, error) {
	_, normalized, err := normalizePhone(query.Phone)
	if err != nil {
		return nil, err
	}
	query.Phone = normalized
	return s.store.FindCandidates(ctx, query)
}

func (s *Service) CreateDraftFromImport(ctx context.Context, actor Actor, cmd ImportDraft) (POI, error) {
	if cmd.ImportRecordID == uuid.Nil {
		// Older internal callers have no import-record durability requirement.
		// Task 8 always supplies the ID and therefore takes the stable branch.
		return s.CreateDraft(ctx, actor, CreateDraft{
			CityID: cmd.CityID, Category: cmd.Category, Location: cmd.Location, Phone: cmd.Phone, PriceCNY: cmd.PriceCNY, PriceRange: cmd.PriceRange,
			SubTypeID: cmd.SubTypeID, CuisineID: cmd.CuisineID, ShoppingID: cmd.ShoppingID, ExperienceID: cmd.ExperienceID, IsHalal: cmd.IsHalal,
			IsVegetarian: cmd.IsVegetarian, SortOrder: cmd.SortOrder, Translations: cmd.Translations, OpeningPeriods: cmd.OpeningPeriods,
		})
	}
	id := importPOIID(cmd.ImportRecordID)
	if existing, err := s.LoadDraft(ctx, id); err == nil {
		if compatibleImportPOI(existing, cmd) {
			return existing, nil
		}
		return POI{}, domainError(CodeIdempotencyConflict, "importRecordId", cmd.ImportRecordID.String())
	} else if !isNotFound(err) {
		return POI{}, err
	}
	created, err := s.createDraft(ctx, actor, CreateDraft{
		CityID:         cmd.CityID,
		Category:       cmd.Category,
		Location:       cmd.Location,
		Phone:          cmd.Phone,
		PriceCNY:       cmd.PriceCNY,
		PriceRange:     cmd.PriceRange,
		SubTypeID:      cmd.SubTypeID,
		CuisineID:      cmd.CuisineID,
		ShoppingID:     cmd.ShoppingID,
		ExperienceID:   cmd.ExperienceID,
		IsHalal:        cmd.IsHalal,
		IsVegetarian:   cmd.IsVegetarian,
		SortOrder:      cmd.SortOrder,
		Translations:   cmd.Translations,
		OpeningPeriods: cmd.OpeningPeriods,
	}, id)
	if err == nil {
		return created, nil
	}
	// A concurrent caller can win the deterministic primary-key insert. The
	// failed transaction has already rolled back, so re-read outside it.
	existing, readErr := s.LoadDraft(ctx, id)
	if readErr == nil && compatibleImportPOI(existing, cmd) {
		return existing, nil
	}
	return POI{}, err
}

func (s *Service) CurrentComparableFields(ctx context.Context, id uuid.UUID) (ComparableFields, error) {
	value, err := s.LoadDraft(ctx, id)
	if err != nil {
		return ComparableFields{}, err
	}
	return comparableFields(value), nil
}
