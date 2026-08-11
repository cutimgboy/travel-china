package objectstore

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func TestAWSClientMapsPrivateObjectOperationsWithoutNetwork(t *testing.T) {
	api := &recordingAWSAPI{body: []byte("workbook"), contentType: XLSXContentType}
	client := newAWSClient(api)

	if err := client.PutObject(context.Background(), "private-imports", "poi-imports/a.xlsx", XLSXContentType, bytes.NewReader([]byte("workbook")), 8); err != nil {
		t.Fatal(err)
	}
	reader, size, contentType, err := client.GetObject(context.Background(), "private-imports", "poi-imports/a.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	got, _ := io.ReadAll(reader)
	if api.put == nil || aws.ToString(api.put.Bucket) != "private-imports" || aws.ToString(api.put.Key) != "poi-imports/a.xlsx" || aws.ToInt64(api.put.ContentLength) != 8 || string(api.putBody) != "workbook" || string(got) != "workbook" || size != 8 || contentType != XLSXContentType {
		t.Fatalf("put/get mapping = %#v body=%q size=%d type=%q", api.put, got, size, contentType)
	}
}

func TestS3ClientOptionsUseExplicitEndpointAndPathStyle(t *testing.T) {
	options := s3.Options{}
	configureS3Client("http://object-store.internal:9000")(&options)
	if !options.UsePathStyle || options.BaseEndpoint == nil || aws.ToString(options.BaseEndpoint) != "http://object-store.internal:9000" {
		t.Fatalf("S3 options = %#v", options)
	}
}

type recordingAWSAPI struct {
	put         *s3.PutObjectInput
	putBody     []byte
	body        []byte
	contentType string
}

func (a *recordingAWSAPI) PutObject(_ context.Context, input *s3.PutObjectInput, _ ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	a.put = input
	a.putBody, _ = io.ReadAll(input.Body)
	return &s3.PutObjectOutput{}, nil
}

func (a *recordingAWSAPI) GetObject(_ context.Context, _ *s3.GetObjectInput, _ ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
	return &s3.GetObjectOutput{Body: io.NopCloser(bytes.NewReader(a.body)), ContentLength: aws.Int64(int64(len(a.body))), ContentType: aws.String(a.contentType)}, nil
}
