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
	ID       uuid.UUID
	CityID   uuid.UUID
	Category Category
	Version  int64
	Location *GeoPoint
	PriceCNY *MoneyCNY
	Phone    *string
}

// ImportDraft deliberately excludes status, derived metrics, publication
// pointers, existing POI identity and update/version fields.
type ImportDraft struct {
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
	return s.CreateDraft(ctx, actor, CreateDraft{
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
	})
}

func (s *Service) CurrentComparableFields(ctx context.Context, id uuid.UUID) (ComparableFields, error) {
	return s.store.CurrentComparableFields(ctx, id)
}
