package objectstore

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sync"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
)

const XLSXContentType = importing.XLSXContentType

type Code string

const (
	CodeSizeMismatch Code = "OBJECT_SIZE_MISMATCH"
	CodeNotFound     Code = "OBJECT_NOT_FOUND"
)

type Error struct{ Code Code }

func (e *Error) Error() string { return string(e.Code) }
func HasCode(err error, code Code) bool {
	var target *Error
	return errors.As(err, &target) && target.Code == code
}

type ObjectInfo = importing.ObjectInfo

type MemoryStore struct {
	mu     sync.RWMutex
	values map[string]memoryObject
}
type memoryObject struct {
	bytes       []byte
	contentType string
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{values: make(map[string]memoryObject)} }
func (s *MemoryStore) PutPrivate(_ context.Context, key string, body io.Reader, size int64, contentType string) error {
	if key == "" || size < 0 {
		return &Error{Code: CodeSizeMismatch}
	}
	value, err := io.ReadAll(io.LimitReader(body, size+1))
	if err != nil {
		return err
	}
	if int64(len(value)) != size {
		return &Error{Code: CodeSizeMismatch}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[key] = memoryObject{bytes: append([]byte(nil), value...), contentType: contentType}
	return nil
}
func (s *MemoryStore) OpenPrivate(_ context.Context, key string) (io.ReadCloser, ObjectInfo, error) {
	s.mu.RLock()
	value, ok := s.values[key]
	s.mu.RUnlock()
	if !ok {
		return nil, ObjectInfo{}, &Error{Code: CodeNotFound}
	}
	copyValue := append([]byte(nil), value.bytes...)
	return io.NopCloser(bytes.NewReader(copyValue)), ObjectInfo{Key: key, Size: int64(len(copyValue)), ContentType: value.contentType, Private: true}, nil
}

var _ importing.ObjectStore = (*MemoryStore)(nil)
