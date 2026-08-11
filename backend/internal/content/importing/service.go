package importing

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

type CreateBatch struct {
	Filename, ContentType                            string
	Body                                             io.Reader
	Size                                             int64
	ParserVersion, NormalizerVersion, MatcherVersion string
	Scope, SourceTimezone                            string
	MaxFileBytes                                     int64
	ParserOptions                                    ParserOptions
}
type Service struct {
	store           Store
	objects         ObjectStore
	parser          WorkbookParser
	poi             poi.ImportTarget
	idGenerator     IDGenerator
	clock           Clock
	requestMetadata poi.RequestMetadataProvider
	conflicts       ResolutionConflictObserver
}

type ServiceOption func(*Service)

func WithRequestMetadataProvider(provider poi.RequestMetadataProvider) ServiceOption {
	return func(service *Service) {
		if provider != nil {
			service.requestMetadata = provider
		}
	}
}

func WithResolutionConflictObserver(observer ResolutionConflictObserver) ServiceOption {
	return func(service *Service) { service.conflicts = observer }
}

func NewService(store Store, objects ObjectStore, parser WorkbookParser, target poi.ImportTarget, ids IDGenerator, clock Clock, optionFns ...ServiceOption) *Service {
	if ids == nil {
		ids = uuid.New
	}
	if clock == nil {
		clock = time.Now
	}
	requestMetadata := poi.RequestMetadataProvider(func(context.Context) poi.RequestMetadata {
		return poi.RequestMetadata{RequestID: "unknown"}
	})
	service := &Service{store: store, objects: objects, parser: parser, poi: target, idGenerator: ids, clock: clock, requestMetadata: requestMetadata}
	for _, apply := range optionFns {
		if apply != nil {
			apply(service)
		}
	}
	return service
}
func (s *Service) CreateBatch(ctx context.Context, actor poi.Actor, cmd CreateBatch) (Batch, error) {
	if cmd.Body == nil || cmd.Size <= 0 || cmd.MaxFileBytes <= 0 || cmd.Size > cmd.MaxFileBytes || cmd.ContentType != XLSXContentType {
		return Batch{}, &DomainError{Code: CodeFileInvalid}
	}
	temp, err := os.CreateTemp("", "poi-import-*.xlsx")
	if err != nil {
		return Batch{}, &DomainError{Code: CodeFileInvalid}
	}
	defer func() { _ = temp.Close(); _ = os.Remove(temp.Name()) }()
	hash := sha256.New()
	count, err := io.Copy(io.MultiWriter(temp, hash), io.LimitReader(cmd.Body, cmd.MaxFileBytes+1))
	if err != nil || count != cmd.Size || count > cmd.MaxFileBytes {
		return Batch{}, &DomainError{Code: CodeFileInvalid}
	}
	if _, err := temp.Seek(0, io.SeekStart); err != nil {
		return Batch{}, &DomainError{Code: CodeFileInvalid}
	}
	parsed, err := s.parser.Parse(ctx, temp, count, cmd.ParserOptions)
	if err != nil || parsed.ParserVersion != cmd.ParserVersion || parsed.NormalizerVersion != cmd.NormalizerVersion {
		return Batch{}, &DomainError{Code: CodeFileInvalid}
	}
	digest := fmt.Sprintf("%x", hash.Sum(nil))
	key := "poi-imports/sha256/" + digest + ".xlsx"
	if _, err := temp.Seek(0, io.SeekStart); err != nil {
		return Batch{}, &DomainError{Code: CodeFileInvalid}
	}
	if err := s.objects.PutPrivate(ctx, key, temp, count, cmd.ContentType); err != nil {
		return Batch{}, &DomainError{Code: CodeFileInvalid}
	}
	now := s.clock().UTC()
	batch := Batch{ID: s.idGenerator(), StorageKey: key, FileSHA256: digest, Filename: cmd.Filename, ContentType: cmd.ContentType, Size: count, ParserVersion: cmd.ParserVersion, NormalizerVersion: cmd.NormalizerVersion, MatcherVersion: cmd.MatcherVersion, Scope: cmd.Scope, SourceTimezone: cmd.SourceTimezone, Status: BatchStatusUploaded, Version: 1, UploadedBy: actor, CreatedAt: now}
	result, _, err := s.store.UpsertBatch(ctx, batch, ProcessRequested{BatchID: batch.ID, Kind: "poi_import.process.requested", OccurredAt: now})
	if err != nil {
		return Batch{}, err
	}
	return result, nil
}
func (s *Service) GetBatch(ctx context.Context, id uuid.UUID) (Batch, error) {
	return s.store.GetBatch(ctx, id)
}
func (s *Service) ListRecords(ctx context.Context, query RecordQuery) (RecordPage, error) {
	return s.store.ListRecords(ctx, query)
}
