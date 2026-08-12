package importing

import (
	"context"
	"encoding/json"
	"reflect"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	platformaudit "github.com/cutimgboy/travel-china/backend/internal/platform/audit"
	"github.com/google/uuid"
)

type ResolutionConflictObservation struct{ Code Code }

type ResolutionConflictObserver interface {
	ObserveResolutionConflict(context.Context, ResolutionConflictObservation)
}

func (s *Service) ResolveRecord(ctx context.Context, actor poi.Actor, cmd ResolveRecord) (Record, error) {
	if actor.ID == uuid.Nil {
		return Record{}, &DomainError{Code: CodeStateConflict}
	}
	request := ResolutionRequest{Command: cmd, Actor: actor, ClaimedAt: s.clock().UTC()}
	resolved, err := s.store.Resolve(ctx, request, func(ctx context.Context, claim ResolutionClaim) (ResolutionCommit, error) {
		record := claim.Record
		var linked *uuid.UUID
		var changes []FieldChange
		switch cmd.Decision {
		case DecisionCreateDraft:
			created, err := s.poi.CreateDraftFromImport(ctx, actor, importDraft(record))
			if err != nil {
				return ResolutionCommit{}, err
			}
			id := created.ID
			linked = &id
		case DecisionLinkExisting:
			if cmd.TargetPOIID == nil {
				return ResolutionCommit{}, &DomainError{Code: CodeStateConflict}
			}
			fields, err := s.poi.CurrentComparableFields(ctx, *cmd.TargetPOIID)
			if err != nil {
				return ResolutionCommit{}, err
			}
			changes = suggestedChanges(s.idGenerator, record, fields)
			id := *cmd.TargetPOIID
			linked = &id
		case DecisionIgnore:
		default:
			return ResolutionCommit{}, &DomainError{Code: CodeStateConflict}
		}
		resolved, err := DecideRecord(record, actor, cmd.Decision, linked, claim.ClaimedAt)
		if err != nil {
			return ResolutionCommit{}, err
		}
		if cmd.Decision == DecisionCreateDraft {
			resolved.LinkedPOIID = linked
		}
		action := "poi_import.record.resolved"
		if cmd.Decision == DecisionIgnore {
			action = "poi_import.record.ignored"
		}
		metadata := s.requestMetadata(ctx)
		if metadata.RequestID == "" {
			metadata.RequestID = "unknown"
		}
		actorID := actor.ID
		audit := platformaudit.Entry{
			ID: s.idGenerator(), ActorID: &actorID, ActorName: actor.Name, Action: action,
			ObjectKind: "poi_import_record", ObjectID: record.ID,
			BeforeVersion: record.Version, AfterVersion: resolved.Version,
			BeforeState: resolutionAuditJSON(record), AfterState: resolutionAuditJSON(resolved),
			RequestID: metadata.RequestID, ClientIP: metadata.ClientIP, OccurredAt: s.clock().UTC(),
		}
		return ResolutionCommit{Record: resolved, ExpectedVersion: cmd.ExpectedVersion, FieldChanges: changes, Audit: audit}, nil
	})
	if HasCode(err, CodeVersionConflict) && s.conflicts != nil {
		s.conflicts.ObserveResolutionConflict(ctx, ResolutionConflictObservation{Code: CodeVersionConflict})
	}
	return resolved, err
}

// IsResolutionReplay reports whether a finalized record already represents
// the exact decision requested by cmd.
func IsResolutionReplay(record Record, cmd ResolveRecord) bool {
	if record.FinalDecision != cmd.Decision {
		return false
	}
	switch cmd.Decision {
	case DecisionLinkExisting:
		return record.Status == RecordStatusLinkExisting && sameResolutionPOI(record.LinkedPOIID, cmd.TargetPOIID)
	case DecisionCreateDraft:
		return record.Status == RecordStatusCreateDraft && record.LinkedPOIID != nil
	case DecisionIgnore:
		return record.Status == RecordStatusIgnored && record.LinkedPOIID == nil && cmd.TargetPOIID == nil
	default:
		return false
	}
}

// IsResolutionClaim reports whether an incomplete durable claim belongs to
// the same immutable decision and target as cmd.
func IsResolutionClaim(record Record, cmd ResolveRecord) bool {
	if record.FinalDecision != cmd.Decision {
		return false
	}
	if IsResolutionReplay(record, cmd) {
		return false
	}
	switch cmd.Decision {
	case DecisionLinkExisting:
		return sameResolutionPOI(record.LinkedPOIID, cmd.TargetPOIID)
	case DecisionCreateDraft, DecisionIgnore:
		return record.LinkedPOIID == nil && cmd.TargetPOIID == nil
	default:
		return false
	}
}

func sameResolutionPOI(left, right *uuid.UUID) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

type resolutionAuditState struct {
	Status        RecordStatus `json:"status"`
	Version       int64        `json:"version"`
	FinalDecision Decision     `json:"finalDecision,omitempty"`
	LinkedPOIID   *uuid.UUID   `json:"linkedPoiId,omitempty"`
}

func resolutionAuditJSON(record Record) json.RawMessage {
	value, _ := json.Marshal(resolutionAuditState{
		Status: record.Status, Version: record.Version,
		FinalDecision: record.FinalDecision, LinkedPOIID: record.LinkedPOIID,
	})
	return value
}

func importDraft(record Record) poi.ImportDraft {
	translations := []poi.TranslationInput{{Locale: "zh", FieldCode: "name", Content: record.Canonical.Name}, {Locale: "zh", FieldCode: "address", Content: record.Canonical.Address}}
	return poi.ImportDraft{ImportRecordID: record.ID, CityID: record.Canonical.CityID, Category: record.Canonical.Category, Location: record.Canonical.Location, Phone: record.Canonical.Phone, PriceCNY: record.Canonical.PriceCNY, SortOrder: 0, Translations: translations, OpeningPeriods: record.Canonical.OpeningPeriods}
}
func suggestedChanges(ids IDGenerator, record Record, fields poi.ComparableFields) []FieldChange {
	changes := make([]FieldChange, 0, 4)
	if record.Canonical.Name != "" && record.Canonical.Name != fields.ChineseName {
		changes = append(changes, fieldChange(ids(), record, fields, FieldName, fields.ChineseName, record.Canonical.Name))
	}
	if record.Canonical.Address != "" && record.Canonical.Address != fields.ChineseAddress {
		changes = append(changes, fieldChange(ids(), record, fields, FieldAddress, fields.ChineseAddress, record.Canonical.Address))
	}
	if record.Canonical.Phone != nil && (fields.Phone == nil || *record.Canonical.Phone != *fields.Phone) {
		changes = append(changes, fieldChange(ids(), record, fields, FieldPhone, fields.Phone, record.Canonical.Phone))
	}
	if record.Canonical.PriceCNY != nil && (fields.PriceCNY == nil || *record.Canonical.PriceCNY != *fields.PriceCNY) {
		changes = append(changes, fieldChange(ids(), record, fields, FieldPriceCNY, fields.PriceCNY, record.Canonical.PriceCNY))
	}
	currentPeriods := comparableOpeningPeriods(fields.OpeningPeriods)
	suggestedPeriods := reviewedOpeningPeriods(record.Canonical.OpeningPeriods)
	if !reflect.DeepEqual(currentPeriods, suggestedPeriods) {
		changes = append(changes, fieldChange(ids(), record, fields, FieldOpeningPeriods, currentPeriods, suggestedPeriods))
	}
	return changes
}

type openingPeriodComparison struct {
	Weekday         int16      `json:"weekday"`
	OpensAt         time.Time  `json:"opensAt"`
	ClosesAt        time.Time  `json:"closesAt"`
	CrossesMidnight bool       `json:"crossesMidnight"`
	ValidFrom       *time.Time `json:"validFrom"`
	ValidUntil      *time.Time `json:"validUntil"`
}

func comparableOpeningPeriods(periods []poi.OpeningPeriod) []openingPeriodComparison {
	result := make([]openingPeriodComparison, len(periods))
	for index, period := range periods {
		result[index] = openingPeriodComparison{
			Weekday: period.Weekday, OpensAt: period.OpensAt, ClosesAt: period.ClosesAt,
			CrossesMidnight: period.CrossesMidnight, ValidFrom: period.ValidFrom, ValidUntil: period.ValidUntil,
		}
	}
	return result
}

func reviewedOpeningPeriods(periods []poi.OpeningPeriodInput) []openingPeriodComparison {
	result := make([]openingPeriodComparison, len(periods))
	for index, period := range periods {
		result[index] = openingPeriodComparison{
			Weekday: period.Weekday, OpensAt: period.OpensAt, ClosesAt: period.ClosesAt,
			CrossesMidnight: period.CrossesMidnight, ValidFrom: period.ValidFrom, ValidUntil: period.ValidUntil,
		}
	}
	return result
}
func fieldChange(id uuid.UUID, record Record, fields poi.ComparableFields, code FieldCode, current, suggested any) FieldChange {
	a, _ := json.Marshal(current)
	b, _ := json.Marshal(suggested)
	return FieldChange{ID: id, RecordID: record.ID, POIID: fields.ID, FieldCode: code, CurrentValue: a, SuggestedValue: b, SuggestionVersion: 1, SourcePOIVersion: fields.Version, Decision: FieldChangePending}
}
