package objectstore

import (
	"context"
	"errors"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/cutimgboy/travel-china/backend/internal/content/importing"
)

// S3Client keeps importing decoupled from the AWS SDK and provider credentials.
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

type awsS3API interface {
	PutObject(context.Context, *awss3.PutObjectInput, ...func(*awss3.Options)) (*awss3.PutObjectOutput, error)
	GetObject(context.Context, *awss3.GetObjectInput, ...func(*awss3.Options)) (*awss3.GetObjectOutput, error)
}

type awsClient struct{ api awsS3API }

func NewAWSClient(ctx context.Context, endpoint, region string) (S3Client, error) {
	if endpoint == "" || region == "" {
		return nil, errors.New("S3 endpoint and region are required")
	}
	cfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(region))
	if err != nil {
		return nil, err
	}
	return newAWSClient(awss3.NewFromConfig(cfg, configureS3Client(endpoint))), nil
}

func newAWSClient(api awsS3API) S3Client { return &awsClient{api: api} }

func configureS3Client(endpoint string) func(*awss3.Options) {
	return func(options *awss3.Options) {
		options.BaseEndpoint = aws.String(endpoint)
		options.UsePathStyle = true
	}
}

func (client *awsClient) PutObject(ctx context.Context, bucket, key, contentType string, body io.Reader, size int64) error {
	_, err := client.api.PutObject(ctx, &awss3.PutObjectInput{
		Bucket: aws.String(bucket), Key: aws.String(key), ContentType: aws.String(contentType),
		ContentLength: aws.Int64(size), Body: body,
	})
	return err
}

func (client *awsClient) GetObject(ctx context.Context, bucket, key string) (io.ReadCloser, int64, string, error) {
	output, err := client.api.GetObject(ctx, &awss3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)})
	if err != nil {
		return nil, 0, "", err
	}
	return output.Body, aws.ToInt64(output.ContentLength), aws.ToString(output.ContentType), nil
}

var _ S3Client = (*awsClient)(nil)
