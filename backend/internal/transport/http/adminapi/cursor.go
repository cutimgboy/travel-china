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
	SortOrder  int32  `json:"s,omitempty"`
	Dictionary string `json:"d,omitempty"`
	OccurredAt string `json:"t,omitempty"`
	ID         string `json:"id"`
}

func encodeAdminPOICursor(value *poi.AdminPOICursor) string {
	if value == nil || value.SortOrder < 0 || value.ID == uuid.Nil {
		return ""
	}
	return encodeCursor(cursorEnvelope{Version: cursorVersion, Kind: "poi", SortOrder: value.SortOrder, ID: value.ID.String()})
}

func decodeAdminPOICursor(value string) (*poi.AdminPOICursor, error) {
	if value == "" {
		return nil, nil
	}
	envelope, err := decodeCursor(value, "poi")
	if err != nil {
		return nil, err
	}
	if envelope.SortOrder < 0 {
		return nil, cursorError()
	}
	id, err := uuid.Parse(envelope.ID)
	if err != nil || id == uuid.Nil {
		return nil, cursorError()
	}
	return &poi.AdminPOICursor{SortOrder: envelope.SortOrder, ID: id}, nil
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
