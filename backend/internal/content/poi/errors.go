package poi

import "fmt"

const (
	CodeCategoryInvalid            = "POI_CATEGORY_INVALID"
	CodeCategoryLocked             = "POI_CATEGORY_LOCKED"
	CodeCoordinateInvalid          = "POI_COORDINATE_INVALID"
	CodeFieldInvalid               = "POI_FIELD_INVALID"
	CodeFieldNotApplicable         = "POI_FIELD_NOT_APPLICABLE"
	CodeDerivedFieldReadOnly       = "POI_DERIVED_FIELD_READ_ONLY"
	CodeReferenceNotFound          = "POI_REFERENCE_NOT_FOUND"
	CodeReferenceDeleted           = "POI_REFERENCE_DELETED"
	CodeReferenceInUse             = "POI_REFERENCE_IN_USE"
	CodeDictionaryKindMismatch     = "POI_DICTIONARY_KIND_MISMATCH"
	CodeDictionaryCategoryMismatch = "POI_DICTIONARY_CATEGORY_MISMATCH"
	CodeDictionaryInactive         = "POI_DICTIONARY_INACTIVE"
	CodeVersionConflict            = "POI_VERSION_CONFLICT"
	CodeActorInvalid               = "POI_ACTOR_INVALID"
)

type DomainError struct {
	Code   string
	Field  string
	Detail string
}

func (e *DomainError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Detail == "" {
		return fmt.Sprintf("%s: %s", e.Code, e.Field)
	}
	return fmt.Sprintf("%s: %s: %s", e.Code, e.Field, e.Detail)
}

func domainError(code, field, detail string) error {
	return &DomainError{Code: code, Field: field, Detail: detail}
}
