package importing

import (
	"errors"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
)

type Code string

const (
	CodeNotFound        Code = "POI_IMPORT_NOT_FOUND"
	CodeStateConflict   Code = "POI_IMPORT_STATE_CONFLICT"
	CodeAlreadyResolved Code = "POI_IMPORT_ALREADY_RESOLVED"
	CodeVersionConflict Code = "POI_IMPORT_VERSION_CONFLICT"
	CodeFileInvalid     Code = "POI_IMPORT_FILE_INVALID"
)

type DomainError struct{ Code Code }

func (e *DomainError) Error() string { return string(e.Code) }
func HasCode(err error, code Code) bool {
	var target *DomainError
	return errors.As(err, &target) && target.Code == code
}

func ValidateBatchTransition(from, to BatchStatus) error {
	legal := map[BatchStatus][]BatchStatus{
		BatchStatusUploaded: {BatchStatusProcessing}, BatchStatusProcessing: {BatchStatusReadyForReview, BatchStatusFailed},
		BatchStatusFailed: {BatchStatusProcessing}, BatchStatusReadyForReview: {BatchStatusApplying}, BatchStatusApplying: {BatchStatusCompleted, BatchStatusFailed},
	}
	for _, allowed := range legal[from] {
		if to == allowed {
			return nil
		}
	}
	return &DomainError{Code: CodeStateConflict}
}

func DecideRecord(record Record, actor poi.Actor, decision Decision, linked *uuid.UUID, now time.Time) (Record, error) {
	if record.FinalDecision != "" {
		return Record{}, &DomainError{Code: CodeAlreadyResolved}
	}
	if actor.ID == uuid.Nil {
		return Record{}, &DomainError{Code: CodeStateConflict}
	}
	switch decision {
	case DecisionCreateDraft:
		record.Status = RecordStatusCreateDraft
	case DecisionLinkExisting:
		if linked == nil {
			return Record{}, &DomainError{Code: CodeStateConflict}
		}
		id := *linked
		record.LinkedPOIID = &id
		record.Status = RecordStatusLinkExisting
	case DecisionIgnore:
		record.Status = RecordStatusIgnored
	default:
		return Record{}, &DomainError{Code: CodeStateConflict}
	}
	record.FinalDecision, record.Version = decision, record.Version+1
	actorID := actor.ID
	record.DecidedBy = &actorID
	at := now.UTC()
	record.DecidedAt = &at
	return record, nil
}

// ValidateResolutionCommand rejects decisions that must never become durable
// claims, before an adapter invokes the POI seam.
func ValidateResolutionCommand(record Record, command ResolveRecord) error {
	if record.Status == RecordStatusInvalid && command.Decision != DecisionIgnore {
		return &DomainError{Code: CodeStateConflict}
	}
	switch command.Decision {
	case DecisionCreateDraft:
		if command.TargetPOIID != nil {
			return &DomainError{Code: CodeStateConflict}
		}
	case DecisionLinkExisting:
		if command.TargetPOIID == nil {
			return &DomainError{Code: CodeStateConflict}
		}
	case DecisionIgnore:
		if command.TargetPOIID != nil {
			return &DomainError{Code: CodeStateConflict}
		}
	default:
		return &DomainError{Code: CodeStateConflict}
	}
	return nil
}
