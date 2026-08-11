package objectstore

import (
	"bytes"
	"context"
	"io"
	"testing"
)

// This catches the S3-compatible adapter changing bucket/key/content metadata
// or treating uploads as public; it uses only the injected client seam.
func TestS3StoreKeepsObjectsPrivateThroughInjectedClient(t *testing.T) {
	client := &recordingS3Client{}
	store := NewS3Store(client, "private-imports")
	if err := store.PutPrivate(context.Background(), "poi-imports/sha256/test.xlsx", bytes.NewReader([]byte("workbook")), 8, XLSXContentType); err != nil {
		t.Fatal(err)
	}
	reader, info, err := store.OpenPrivate(context.Background(), "poi-imports/sha256/test.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if got, _ := io.ReadAll(reader); string(got) != "workbook" || client.putBucket != "private-imports" || client.putKey != "poi-imports/sha256/test.xlsx" || client.putContentType != XLSXContentType || !info.Private {
		t.Fatalf("S3 private result = body:%q client:%#v info:%#v", got, client, info)
	}
}

type recordingS3Client struct {
	putBucket, putKey, putContentType string
	values                            map[string][]byte
}

func (c *recordingS3Client) PutObject(_ context.Context, bucket, key, contentType string, body io.Reader, size int64) error {
	value, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	if int64(len(value)) != size {
		return &Error{Code: CodeSizeMismatch}
	}
	if c.values == nil {
		c.values = map[string][]byte{}
	}
	c.putBucket, c.putKey, c.putContentType = bucket, key, contentType
	c.values[key] = append([]byte(nil), value...)
	return nil
}
func (c *recordingS3Client) GetObject(_ context.Context, _ string, key string) (io.ReadCloser, int64, string, error) {
	value, ok := c.values[key]
	if !ok {
		return nil, 0, "", &Error{Code: CodeNotFound}
	}
	return io.NopCloser(bytes.NewReader(value)), int64(len(value)), XLSXContentType, nil
}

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
