package importing

import (
	"context"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	platformaudit "github.com/cutimgboy/travel-china/backend/internal/platform/audit"
	"github.com/google/uuid"
)

func (s *Service) ResolveRecord(ctx context.Context, actor poi.Actor, cmd ResolveRecord) (Record, error) {
	record, err := s.store.GetRecord(ctx, cmd.RecordID)
	if err != nil {
		return Record{}, err
	}
	if record.FinalDecision != "" {
		return record, nil
	}
	if record.Version != cmd.ExpectedVersion {
		return Record{}, &DomainError{Code: CodeVersionConflict}
	}
	var linked *uuid.UUID
	var changes []FieldChange
	switch cmd.Decision {
	case DecisionCreateDraft:
		created, err := s.poi.CreateDraftFromImport(ctx, actor, importDraft(record))
		if err != nil {
			return Record{}, err
		}
		id := created.ID
		linked = &id
	case DecisionLinkExisting:
		if cmd.TargetPOIID == nil {
			return Record{}, &DomainError{Code: CodeStateConflict}
		}
		fields, err := s.poi.CurrentComparableFields(ctx, *cmd.TargetPOIID)
		if err != nil {
			return Record{}, err
		}
		changes = suggestedChanges(s.idGenerator, record, fields)
		id := *cmd.TargetPOIID
		linked = &id
	case DecisionIgnore:
	default:
		return Record{}, &DomainError{Code: CodeStateConflict}
	}
	resolved, err := DecideRecord(record, actor, cmd.Decision, linked, s.clock())
	if err != nil {
		return Record{}, err
	}
	if cmd.Decision == DecisionCreateDraft {
		resolved.LinkedPOIID = linked
	}
	action := "poi_import.record.resolved"
	if cmd.Decision == DecisionIgnore {
		action = "poi_import.record.ignored"
	}
	actorID := actor.ID
	audit := platformaudit.Entry{ID: s.idGenerator(), ActorID: &actorID, ActorName: actor.Name, Action: action, ObjectKind: "poi_import_record", ObjectID: record.ID, BeforeVersion: record.Version, AfterVersion: resolved.Version, RequestID: cmd.IdempotencyKey, OccurredAt: s.clock().UTC()}
	return s.store.CommitResolution(ctx, ResolutionCommit{Record: resolved, ExpectedVersion: cmd.ExpectedVersion, FieldChanges: changes, Audit: audit})
}
func importDraft(record Record) poi.ImportDraft {
	translations := []poi.TranslationInput{{Locale: "zh", FieldCode: "name", Content: record.Canonical.Name}, {Locale: "zh", FieldCode: "address", Content: record.Canonical.Address}}
	return poi.ImportDraft{ImportRecordID: record.ID, CityID: record.Canonical.CityID, Category: record.Canonical.Category, Location: record.Canonical.Location, Phone: record.Canonical.Phone, PriceCNY: record.Canonical.PriceCNY, SortOrder: 0, Translations: translations, OpeningPeriods: record.Canonical.OpeningPeriods}
}
func suggestedChanges(ids IDGenerator, record Record, fields poi.ComparableFields) []FieldChange {
	changes := make([]FieldChange, 0, 4)
	if record.Canonical.Name != "" && record.Canonical.Name != fields.ChineseName {
		changes = append(changes, FieldChange{ID: ids(), RecordID: record.ID, POIID: fields.ID, FieldCode: FieldName, SourcePOIVersion: fields.Version, Decision: FieldChangePending})
	}
	if record.Canonical.Address != "" && record.Canonical.Address != fields.ChineseAddress {
		changes = append(changes, FieldChange{ID: ids(), RecordID: record.ID, POIID: fields.ID, FieldCode: FieldAddress, SourcePOIVersion: fields.Version, Decision: FieldChangePending})
	}
	if record.Canonical.Phone != nil && (fields.Phone == nil || *record.Canonical.Phone != *fields.Phone) {
		changes = append(changes, FieldChange{ID: ids(), RecordID: record.ID, POIID: fields.ID, FieldCode: FieldPhone, SourcePOIVersion: fields.Version, Decision: FieldChangePending})
	}
	if record.Canonical.PriceCNY != nil && (fields.PriceCNY == nil || *record.Canonical.PriceCNY != *fields.PriceCNY) {
		changes = append(changes, FieldChange{ID: ids(), RecordID: record.ID, POIID: fields.ID, FieldCode: FieldPriceCNY, SourcePOIVersion: fields.Version, Decision: FieldChangePending})
	}
	if len(record.Canonical.OpeningPeriods) != len(fields.OpeningPeriods) {
		changes = append(changes, FieldChange{ID: ids(), RecordID: record.ID, POIID: fields.ID, FieldCode: FieldOpeningPeriods, SourcePOIVersion: fields.Version, Decision: FieldChangePending})
	}
	return changes
}
