package poi

import (
	"context"

	"github.com/cutimgboy/travel-china/backend/internal/platform/jobs"
	"github.com/google/uuid"
)

type OrphanFamily string

const (
	FamilyCity                         OrphanFamily = "city"
	FamilyDictionaryType               OrphanFamily = "dictionary_type"
	FamilyDictionaryCuisine            OrphanFamily = "dictionary_cuisine"
	FamilyDictionaryShoppingType       OrphanFamily = "dictionary_shopping_type"
	FamilyDictionaryExperienceCategory OrphanFamily = "dictionary_experience_category"
	FamilyDictionaryFacility           OrphanFamily = "dictionary_facility"
	FamilyDictionaryTranslation        OrphanFamily = "dictionary_translation"
	FamilyMedia                        OrphanFamily = "media"
	FamilyPOITranslation               OrphanFamily = "poi_translation"
	FamilyPOIOpeningPeriod             OrphanFamily = "poi_opening_period"
	FamilyPOIMedia                     OrphanFamily = "poi_media"
	FamilyPOIMediaTranslation          OrphanFamily = "poi_media_translation"
	FamilyPOIFacilityLink              OrphanFamily = "poi_facility_link"
	FamilyPOIEmbassy                   OrphanFamily = "poi_embassy"
	FamilyPOIStatusLog                 OrphanFamily = "poi_status_log"
	FamilyCurrentPublication           OrphanFamily = "current_publication"
	FamilyPublicationPOI               OrphanFamily = "publication_poi"
	FamilyPublicationCity              OrphanFamily = "publication_city"
	FamilyImportBatchSource            OrphanFamily = "import_batch_source"
	FamilyImportJob                    OrphanFamily = "import_job"
	FamilyProcessJobBatch              OrphanFamily = "process_job_batch"
	FamilyImportRecordBatch            OrphanFamily = "import_record_batch"
	FamilyImportRecordPOI              OrphanFamily = "import_record_poi"
	FamilyImportMatchRecord            OrphanFamily = "import_match_record"
	FamilyImportMatchPOI               OrphanFamily = "import_match_poi"
	FamilyImportChangeRecord           OrphanFamily = "import_change_record"
	FamilyImportChangePOI              OrphanFamily = "import_change_poi"
	FamilyOutboxAggregate              OrphanFamily = "outbox_aggregate"
	FamilyActorReference               OrphanFamily = "actor_reference"
)

type OrphanFinding struct {
	Family    OrphanFamily
	Count     int64
	SampleIDs []uuid.UUID
}

type OrphanReport struct {
	Total    int64
	Families []OrphanFinding
}

type ReferenceStore interface {
	FindOrphans(ctx context.Context, sampleLimit int) ([]OrphanFinding, error)
}

type ReferenceReconciler struct {
	store       ReferenceStore
	sampleLimit int
}

func NewReferenceReconciler(store ReferenceStore, sampleLimit int) *ReferenceReconciler {
	if sampleLimit < 1 {
		sampleLimit = 10
	}
	if sampleLimit > 100 {
		sampleLimit = 100
	}
	return &ReferenceReconciler{store: store, sampleLimit: sampleLimit}
}

func (r *ReferenceReconciler) Reconcile(ctx context.Context) (OrphanReport, error) {
	rows, err := r.store.FindOrphans(ctx, r.sampleLimit)
	if err != nil {
		return OrphanReport{}, err
	}
	report := OrphanReport{Families: make([]OrphanFinding, len(rows))}
	for index, row := range rows {
		report.Total += row.Count
		row.SampleIDs = append([]uuid.UUID(nil), row.SampleIDs...)
		if len(row.SampleIDs) > r.sampleLimit {
			row.SampleIDs = row.SampleIDs[:r.sampleLimit]
		}
		report.Families[index] = row
	}
	return report, nil
}

type ReferenceOrphanObserver interface {
	ObserveReferenceOrphans(ctx context.Context, observation ReferenceObservation)
}

type ReferenceObservation struct {
	JobID     uuid.UUID
	DedupeKey string
	Report    OrphanReport
}

type ReferenceJobHandler struct {
	reconciler *ReferenceReconciler
	observer   ReferenceOrphanObserver
}

func NewReferenceJobHandler(reconciler *ReferenceReconciler, observer ReferenceOrphanObserver) *ReferenceJobHandler {
	return &ReferenceJobHandler{reconciler: reconciler, observer: observer}
}

func (*ReferenceJobHandler) Kind() string { return "reference.reconcile" }

func (h *ReferenceJobHandler) Handle(ctx context.Context, job jobs.Job) error {
	report, err := h.reconciler.Reconcile(ctx)
	if err != nil {
		return err
	}
	if h.observer != nil {
		h.observer.ObserveReferenceOrphans(ctx, ReferenceObservation{JobID: job.ID, DedupeKey: job.DedupeKey, Report: report})
	}
	return nil
}

var _ jobs.Handler = (*ReferenceJobHandler)(nil)
