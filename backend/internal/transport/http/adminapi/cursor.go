package adminapi

import (
	"encoding/base64"
	"encoding/json"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

func encodeImportRecordCursor(value *uuid.UUID) string {
	if value == nil || *value == uuid.Nil {
		return ""
	}
	return encodeCursor(cursorEnvelope{Version: cursorVersion, Kind: "import_record", ID: value.String()})
}

func decodeImportRecordCursor(value string) (*uuid.UUID, error) {
	if value == "" {
		return nil, nil
	}
	envelope, err := decodeCursor(value, "import_record")
	if err != nil {
		return nil, &importing.DomainError{Code: importing.CodeNotFound}
	}
	id, err := uuid.Parse(envelope.ID)
	if err != nil || id == uuid.Nil {
		return nil, &importing.DomainError{Code: importing.CodeNotFound}
	}
	return &id, nil
}

const cursorVersion = 1

type cursorEnvelope struct {
	Version    int    `json:"v"`
	Kind       string `json:"k"`
	Sort       string `json:"o,omitempty"`
	SortOrder  int32  `json:"s,omitempty"`
	UpdatedAt  string `json:"u,omitempty"`
	Dictionary string `json:"d,omitempty"`
	OccurredAt string `json:"t,omitempty"`
	ID         string `json:"id"`
}

func encodeAdminPOICursor(value *poi.AdminPOICursor) string {
	if value == nil || value.ID == uuid.Nil {
		return ""
	}
	sort := value.Sort
	if sort == "" {
		sort = poi.AdminSortOrder
	}
	envelope := cursorEnvelope{Version: cursorVersion, Kind: "poi", Sort: string(sort), ID: value.ID.String()}
	switch sort {
	case poi.AdminSortOrder:
		if value.SortOrder < 0 {
			return ""
		}
		envelope.SortOrder = value.SortOrder
	case poi.AdminSortUpdatedAt:
		if value.UpdatedAt.IsZero() {
			return ""
		}
		envelope.UpdatedAt = value.UpdatedAt.UTC().Format(time.RFC3339Nano)
	default:
		return ""
	}
	return encodeCursor(envelope)
}

func decodeAdminPOICursor(value string) (*poi.AdminPOICursor, error) {
	return decodeAdminPOICursorForSort(value, poi.AdminSortOrder)
}

func decodeAdminPOICursorForSort(value string, sort poi.AdminListSort) (*poi.AdminPOICursor, error) {
	if value == "" {
		return nil, nil
	}
	envelope, err := decodeCursor(value, "poi")
	if err != nil {
		return nil, err
	}
	if sort == "" {
		sort = poi.AdminSortOrder
	}
	if envelope.Sort != string(sort) {
		return nil, cursorError()
	}
	id, err := uuid.Parse(envelope.ID)
	if err != nil || id == uuid.Nil {
		return nil, cursorError()
	}
	cursor := &poi.AdminPOICursor{Sort: sort, ID: id}
	switch sort {
	case poi.AdminSortOrder:
		if envelope.SortOrder < 0 {
			return nil, cursorError()
		}
		cursor.SortOrder = envelope.SortOrder
	case poi.AdminSortUpdatedAt:
		updatedAt, err := time.Parse(time.RFC3339Nano, envelope.UpdatedAt)
		if err != nil || updatedAt.IsZero() {
			return nil, cursorError()
		}
		cursor.UpdatedAt = updatedAt.UTC()
	default:
		return nil, cursorError()
	}
	return cursor, nil
}

func encodeDictionaryCursor(value *poi.DictionaryCursor) string {
	if value == nil {
		return ""
	}
	return encodeCursor(cursorEnvelope{Version: cursorVersion, Kind: "dictionary", Dictionary: string(value.Kind), ID: value.ID.String()})
}

func decodeDictionaryCursor(value string) (*poi.DictionaryCursor, error) {
	if value == "" {
		return nil, nil
	}
	envelope, err := decodeCursor(value, "dictionary")
	if err != nil {
		return nil, err
	}
	kind := poi.DictionaryKind(envelope.Dictionary)
	if !validDictionaryCursorKind(kind) {
		return nil, cursorError()
	}
	id, err := uuid.Parse(envelope.ID)
	if err != nil || id == uuid.Nil {
		return nil, cursorError()
	}
	return &poi.DictionaryCursor{Kind: kind, ID: id}, nil
}

func encodeEditorReferenceCursor(value *poi.EditorReferenceCursor) string {
	if value == nil || value.ID == uuid.Nil {
		return ""
	}
	return encodeCursor(cursorEnvelope{Version: cursorVersion, Kind: "editor_reference", Dictionary: string(value.Kind), ID: value.ID.String()})
}

func decodeEditorReferenceCursor(value string) (*poi.EditorReferenceCursor, error) {
	if value == "" {
		return nil, nil
	}
	envelope, err := decodeCursor(value, "editor_reference")
	if err != nil {
		return nil, err
	}
	kind := poi.EditorReferenceKind(envelope.Dictionary)
	if kind != poi.EditorReferenceCity && kind != poi.EditorReferenceMediaAsset {
		return nil, cursorError()
	}
	id, err := uuid.Parse(envelope.ID)
	if err != nil || id == uuid.Nil {
		return nil, cursorError()
	}
	return &poi.EditorReferenceCursor{Kind: kind, ID: id}, nil
}

func encodeStatusLogCursor(value *poi.StatusLogCursor) string {
	if value == nil {
		return ""
	}
	return encodeCursor(cursorEnvelope{Version: cursorVersion, Kind: "status", OccurredAt: value.OccurredAt.UTC().Format(time.RFC3339Nano), ID: value.ID.String()})
}

func decodeStatusLogCursor(value string) (*poi.StatusLogCursor, error) {
	if value == "" {
		return nil, nil
	}
	envelope, err := decodeCursor(value, "status")
	if err != nil {
		return nil, err
	}
	occurredAt, err := time.Parse(time.RFC3339Nano, envelope.OccurredAt)
	if err != nil || occurredAt.IsZero() {
		return nil, cursorError()
	}
	id, err := uuid.Parse(envelope.ID)
	if err != nil || id == uuid.Nil {
		return nil, cursorError()
	}
	return &poi.StatusLogCursor{OccurredAt: occurredAt.UTC(), ID: id}, nil
}

func encodeCursor(value cursorEnvelope) string {
	encoded, _ := json.Marshal(value)
	return base64.RawURLEncoding.EncodeToString(encoded)
}

func decodeCursor(value, kind string) (cursorEnvelope, error) {
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return cursorEnvelope{}, cursorError()
	}
	var envelope cursorEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil || envelope.Version != cursorVersion || envelope.Kind != kind {
		return cursorEnvelope{}, cursorError()
	}
	return envelope, nil
}

func cursorError() error {
	return &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "cursor"}
}

func validDictionaryCursorKind(value poi.DictionaryKind) bool {
	switch value {
	case poi.DictionaryType, poi.DictionaryCuisine, poi.DictionaryShoppingType, poi.DictionaryExperienceCategory, poi.DictionaryFacility:
		return true
	default:
		return false
	}
}
