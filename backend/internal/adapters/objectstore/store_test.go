package objectstore

import (
	"bytes"
	"context"
	"io"
	"testing"
)

// This catches the private in-memory adapter retaining a caller-owned buffer or
// returning metadata/body different from what was uploaded. It performs no I/O.
func TestMemoryStorePutAndOpenPrivateCopiesBytesAndMetadata(t *testing.T) {
	store := NewMemoryStore()
	body := []byte("private workbook bytes")
	if err := store.PutPrivate(context.Background(), "poi-imports/sha256/test.xlsx", bytes.NewReader(body), int64(len(body)), XLSXContentType); err != nil {
		t.Fatal(err)
	}
	body[0] = 'X'

	reader, info, err := store.OpenPrivate(context.Background(), "poi-imports/sha256/test.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "private workbook bytes" || info.Size != 22 || info.ContentType != XLSXContentType || !info.Private {
		t.Fatalf("body/info = %q/%#v", got, info)
	}
}

// This catches a short/long upload being accepted with misleading object
// metadata. The error is deliberately asserted only by stable code.
func TestMemoryStoreRejectsDeclaredSizeMismatch(t *testing.T) {
	store := NewMemoryStore()
	err := store.PutPrivate(context.Background(), "poi-imports/sha256/test.xlsx", bytes.NewReader([]byte("short")), 99, XLSXContentType)
	if !HasCode(err, CodeSizeMismatch) {
		t.Fatalf("PutPrivate error = %v, want %s", err, CodeSizeMismatch)
	}
	if _, _, err := store.OpenPrivate(context.Background(), "poi-imports/sha256/test.xlsx"); !HasCode(err, CodeNotFound) {
		t.Fatalf("mismatched object persisted: %v", err)
	}
}
