package publicapi

import (
	"encoding/base64"
	"encoding/json"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

const publicCursorVersion = 1

type publicCursorEnvelope struct {
	Version   int    `json:"v"`
	Kind      string `json:"k"`
	SortOrder int32  `json:"s"`
	POIID     string `json:"id"`
}

func encodePublicPOICursor(value *poi.PublicPOICursor) string {
	if value == nil || value.SortOrder < 0 || value.POIID == uuid.Nil {
		return ""
	}
	raw, _ := json.Marshal(publicCursorEnvelope{
		Version: publicCursorVersion, Kind: "public-poi",
		SortOrder: value.SortOrder, POIID: value.POIID.String(),
	})
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodePublicPOICursor(value string) (*poi.PublicPOICursor, error) {
	if value == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, publicCursorError()
	}
	var envelope publicCursorEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil || envelope.Version != publicCursorVersion || envelope.Kind != "public-poi" || envelope.SortOrder < 0 {
		return nil, publicCursorError()
	}
	id, err := uuid.Parse(envelope.POIID)
	if err != nil || id == uuid.Nil {
		return nil, publicCursorError()
	}
	return &poi.PublicPOICursor{SortOrder: envelope.SortOrder, POIID: id}, nil
}

func publicCursorError() error {
	return &poi.DomainError{Code: poi.CodeFieldInvalid, Field: "cursor"}
}
