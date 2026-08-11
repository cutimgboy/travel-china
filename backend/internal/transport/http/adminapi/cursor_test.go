package adminapi

import (
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

func TestCursorCodecRoundTripsTypedKeysets(t *testing.T) {
	poiCursor := poi.AdminPOICursor{Sort: poi.AdminSortOrder, SortOrder: 7, ID: uuid.MustParse("00000000-0000-4000-8000-000000000007")}
	dictionaryCursor := poi.DictionaryCursor{Kind: poi.DictionaryShoppingType, ID: uuid.MustParse("00000000-0000-4000-8000-000000000008")}
	statusCursor := poi.StatusLogCursor{OccurredAt: time.Date(2026, 8, 10, 8, 0, 0, 123, time.UTC), ID: uuid.MustParse("00000000-0000-4000-8000-000000000009")}

	if got, err := decodeAdminPOICursor(encodeAdminPOICursor(&poiCursor)); err != nil || got == nil || *got != poiCursor {
		t.Fatalf("POI cursor round trip = %#v, %v", got, err)
	}
	if got, err := decodeDictionaryCursor(encodeDictionaryCursor(&dictionaryCursor)); err != nil || got == nil || *got != dictionaryCursor {
		t.Fatalf("dictionary cursor round trip = %#v, %v", got, err)
	}
	if got, err := decodeStatusLogCursor(encodeStatusLogCursor(&statusCursor)); err != nil || got == nil || *got != statusCursor {
		t.Fatalf("status cursor round trip = %#v, %v", got, err)
	}
}

func TestCursorCodecRejectsMalformedOpaqueValues(t *testing.T) {
	for name, decode := range map[string]func(string) (any, error){
		"poi":        func(value string) (any, error) { return decodeAdminPOICursor(value) },
		"dictionary": func(value string) (any, error) { return decodeDictionaryCursor(value) },
		"status":     func(value string) (any, error) { return decodeStatusLogCursor(value) },
	} {
		t.Run(name, func(t *testing.T) {
			_, err := decode("not-a-cursor")
			assertAdminDomainError(t, err, poi.CodeFieldInvalid, "cursor")
		})
	}
}

func TestCursorCodecRejectsCraftedZeroKeysets(t *testing.T) {
	tests := []struct {
		name   string
		value  string
		decode func(string) (any, error)
	}{
		{
			name:  "poi nil UUID",
			value: encodeCursor(cursorEnvelope{Version: cursorVersion, Kind: "poi", SortOrder: 1, ID: uuid.Nil.String()}),
			decode: func(value string) (any, error) {
				return decodeAdminPOICursor(value)
			},
		},
		{
			name:  "poi negative sort order",
			value: encodeCursor(cursorEnvelope{Version: cursorVersion, Kind: "poi", SortOrder: -1, ID: uuid.New().String()}),
			decode: func(value string) (any, error) {
				return decodeAdminPOICursor(value)
			},
		},
		{
			name:  "dictionary nil UUID",
			value: encodeCursor(cursorEnvelope{Version: cursorVersion, Kind: "dictionary", Dictionary: string(poi.DictionaryCuisine), ID: uuid.Nil.String()}),
			decode: func(value string) (any, error) {
				return decodeDictionaryCursor(value)
			},
		},
		{
			name:  "status nil UUID",
			value: encodeCursor(cursorEnvelope{Version: cursorVersion, Kind: "status", OccurredAt: time.Now().UTC().Format(time.RFC3339Nano), ID: uuid.Nil.String()}),
			decode: func(value string) (any, error) {
				return decodeStatusLogCursor(value)
			},
		},
		{
			name:  "status zero time",
			value: encodeCursor(cursorEnvelope{Version: cursorVersion, Kind: "status", OccurredAt: time.Time{}.UTC().Format(time.RFC3339Nano), ID: uuid.New().String()}),
			decode: func(value string) (any, error) {
				return decodeStatusLogCursor(value)
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := test.decode(test.value)
			assertAdminDomainError(t, err, poi.CodeFieldInvalid, "cursor")
		})
	}
}

func TestAdminPOICursorEncoderNeverEmitsUndecodableNegativeSortOrder(t *testing.T) {
	encoded := encodeAdminPOICursor(&poi.AdminPOICursor{SortOrder: -1, ID: uuid.New()})
	if encoded != "" {
		t.Fatalf("encoded negative sort-order cursor = %q, want omitted cursor", encoded)
	}
}

func TestAdminPOICursorIsBoundToSelectedSort(t *testing.T) {
	t.Parallel()

	updatedAtCursor := &poi.AdminPOICursor{
		Sort:      poi.AdminSortUpdatedAt,
		UpdatedAt: time.Date(2026, 8, 11, 10, 0, 0, 0, time.UTC),
		ID:        uuid.New(),
	}
	encoded := encodeAdminPOICursor(updatedAtCursor)
	if encoded == "" {
		t.Fatal("updatedAt cursor was omitted")
	}
	got, err := decodeAdminPOICursorForSort(encoded, poi.AdminSortUpdatedAt)
	if err != nil || got == nil || *got != *updatedAtCursor {
		t.Fatalf("updatedAt cursor round trip = %#v, %v", got, err)
	}
	if _, err := decodeAdminPOICursorForSort(encoded, poi.AdminSortOrder); err == nil {
		t.Fatal("updatedAt cursor was accepted for sortOrder")
	} else {
		assertAdminDomainError(t, err, poi.CodeFieldInvalid, "cursor")
	}
}
