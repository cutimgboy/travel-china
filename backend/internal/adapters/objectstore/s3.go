package objectstore

import (
	"context"
	"io"

	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
)

// S3Client is deliberately small so bootstrap can later bind the AWS SDK v2
// client without coupling importing to an SDK or provider credentials.
type S3Client interface {
	PutObject(ctx context.Context, bucket, key, contentType string, body io.Reader, size int64) error
	GetObject(ctx context.Context, bucket, key string) (io.ReadCloser, int64, string, error)
}

// S3Store represents a private, S3-compatible bucket. Endpoint and path-style
// configuration belongs in the production bootstrap adapter, not importing.
type S3Store struct {
	client S3Client
	bucket string
}

func NewS3Store(client S3Client, bucket string) *S3Store {
	return &S3Store{client: client, bucket: bucket}
}
func (s *S3Store) PutPrivate(ctx context.Context, key string, body io.Reader, size int64, contentType string) error {
	return s.client.PutObject(ctx, s.bucket, key, contentType, body, size)
}
func (s *S3Store) OpenPrivate(ctx context.Context, key string) (io.ReadCloser, importing.ObjectInfo, error) {
	body, size, contentType, err := s.client.GetObject(ctx, s.bucket, key)
	if err != nil {
		return nil, importing.ObjectInfo{}, err
	}
	return body, importing.ObjectInfo{Key: key, Size: size, ContentType: contentType, Private: true}, nil
}

var _ importing.ObjectStore = (*S3Store)(nil)
