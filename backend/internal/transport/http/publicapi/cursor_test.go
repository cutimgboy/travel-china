package publicapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"testing"

	generated "github.com/cutimgboy/travel-china/backend/gen/publicapi"
	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

func TestPublicCursorRoundTripsTypedSortOrderAndPOIID(t *testing.T) {
	want := poi.PublicPOICursor{SortOrder: 17, POIID: uuid.MustParse("10000000-0000-4000-8000-000000000017")}
	encoded := encodePublicPOICursor(&want)
	if encoded == "" || encoded == want.POIID.String() {
		t.Fatalf("opaque cursor = %q", encoded)
	}
	got, err := decodePublicPOICursor(encoded)
	if err != nil || got == nil || *got != want {
		t.Fatalf("cursor round trip = %#v, %v; want %#v", got, err, want)
	}
	if got, err := decodePublicPOICursor(""); err != nil || got != nil {
		t.Fatalf("empty cursor = %#v, %v; want nil", got, err)
	}
}

func TestPublicCursorRejectsMalformedWrongTypeAndInvalidKeysets(t *testing.T) {
	validID := uuid.MustParse("10000000-0000-4000-8000-000000000001")
	tests := []struct {
		name  string
		value string
	}{
		{name: "malformed base64", value: "not-a-cursor"},
		{name: "wrong cursor type", value: craftedPublicCursor(1, "poi", 7, validID.String())},
		{name: "wrong version", value: craftedPublicCursor(2, "public-poi", 7, validID.String())},
		{name: "negative sort order", value: craftedPublicCursor(1, "public-poi", -1, validID.String())},
		{name: "nil POI ID", value: craftedPublicCursor(1, "public-poi", 7, uuid.Nil.String())},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := decodePublicPOICursor(test.value)
			assertPublicDomainError(t, err, poi.CodeFieldInvalid, "cursor")
		})
	}
}

func TestPublicHandlerMapsMalformedAndWrongTypeCursorToGenerated400(t *testing.T) {
	validID := uuid.MustParse("10000000-0000-4000-8000-000000000001")
	for _, value := range []string{
		"not-a-cursor",
		craftedPublicCursor(1, "poi", 7, validID.String()),
	} {
		value := generated.Cursor(value)
		store := &fakePublicPOIStore{}
		handler := NewHandler(store, fakePublicMediaURLResolver{}, &recordingLocaleFallbackObserver{})
		response, err := handler.ListPois(context.Background(), generated.ListPoisRequestObject{Params: generated.ListPoisParams{Locale: generated.En, Cursor: &value}})
		if err != nil {
			t.Fatalf("ListPois invalid cursor returned transport error: %v", err)
		}
		if _, ok := response.(generated.ListPois400ApplicationProblemPlusJSONResponse); !ok {
			t.Fatalf("invalid cursor response = %T, want generated 400", response)
		}
		if store.listCalls != 0 {
			t.Fatalf("invalid cursor reached store %d times", store.listCalls)
		}
	}
}

func craftedPublicCursor(version int, kind string, sortOrder int32, id string) string {
	raw, _ := json.Marshal(map[string]any{"v": version, "k": kind, "s": sortOrder, "id": id})
	return base64.RawURLEncoding.EncodeToString(raw)
}
