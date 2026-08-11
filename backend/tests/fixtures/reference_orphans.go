package fixtures

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/content/poi"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// InjectReferenceOrphans creates exactly one invalid source row for every
// reference family understood by the V1 reconciler. It deliberately also
// inserts unknown future kinds to prove the reconciler does not guess targets.
func InjectReferenceOrphans(t testing.TB, ctx context.Context, pool *pgxpool.Pool, validCityID uuid.UUID) map[poi.OrphanFamily][]uuid.UUID {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Microsecond)
	ids := make(map[poi.OrphanFamily][]uuid.UUID)
	newID := func(family poi.OrphanFamily) uuid.UUID {
		id := uuid.New()
		ids[family] = append(ids[family], id)
		return id
	}
	validPOI := uuid.New()
	mustExec(t, ctx, pool, `INSERT INTO content.pois (id,city_id,poi_category,status,version,created_at,updated_at) VALUES ($1,$2,'attraction','draft',1,$3,$3)`, validPOI, validCityID, now)
	var validMedia, validFacility uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT id FROM platform.media_assets ORDER BY id LIMIT 1`).Scan(&validMedia); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT id FROM content.poi_facilities WHERE status='active' ORDER BY id LIMIT 1`).Scan(&validFacility); err != nil {
		t.Fatal(err)
	}
	insertPOI := func(family poi.OrphanFamily, category, column string) {
		id := newID(family)
		query := fmt.Sprintf(`INSERT INTO content.pois (id,city_id,poi_category,status,version,%s,created_at,updated_at) VALUES ($1,$2,$3,'draft',1,$4,$5,$5)`, column)
		mustExec(t, ctx, pool, query, id, validCityID, category, uuid.New(), now)
	}
	cityID := newID(poi.FamilyCity)
	mustExec(t, ctx, pool, `INSERT INTO content.pois (id,city_id,poi_category,status,version,created_at,updated_at) VALUES ($1,$2,'attraction','draft',1,$3,$3)`, cityID, uuid.New(), now)
	crossTypeID := uuid.New()
	mustExec(t, ctx, pool, `INSERT INTO content.poi_types (id,poi_category,code,created_at,updated_at) VALUES ($1,'museum',$2,$3,$3)`, crossTypeID, "cross_type_"+strings.ReplaceAll(crossTypeID.String(), "-", ""), now)
	typePOIID := newID(poi.FamilyDictionaryType)
	mustExec(t, ctx, pool, `INSERT INTO content.pois (id,city_id,poi_category,status,version,sub_type_id,created_at,updated_at) VALUES ($1,$2,'attraction','draft',1,$3,$4,$4)`, typePOIID, validCityID, crossTypeID, now)
	insertPOI(poi.FamilyDictionaryCuisine, "restaurant", "cuisine_id")
	inactiveCuisine, inactiveCuisineSource := uuid.New(), uuid.New()
	mustExec(t, ctx, pool, `INSERT INTO content.poi_cuisines (id,code,status,created_at,updated_at) VALUES ($1,$2,'inactive',$3,$3)`, inactiveCuisine, "inactive_"+strings.ReplaceAll(inactiveCuisine.String(), "-", ""), now)
	mustExec(t, ctx, pool, `INSERT INTO content.pois (id,city_id,poi_category,status,version,cuisine_id,created_at,updated_at) VALUES ($1,$2,'restaurant','draft',1,$3,$4,$4)`, inactiveCuisineSource, validCityID, inactiveCuisine, now)
	insertPOI(poi.FamilyDictionaryShoppingType, "shopping", "shopping_type_id")
	insertPOI(poi.FamilyDictionaryExperienceCategory, "experience", "experience_category_id")
	dictionaryTranslationID := newID(poi.FamilyDictionaryTranslation)
	mustExec(t, ctx, pool, `INSERT INTO content.dictionary_translations (id,dictionary_kind,dictionary_item_id,locale,name,created_at,updated_at) VALUES ($1,'type',$2,'zh','orphan',$3,$3)`, dictionaryTranslationID, uuid.New(), now)
	facilityDictionaryID := newID(poi.FamilyDictionaryFacility)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_facility_links (id,poi_id,facility_id,created_at) VALUES ($1,$2,$3,$4)`, facilityDictionaryID, validPOI, uuid.New(), now)
	mediaID := newID(poi.FamilyMedia)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_media (id,poi_id,media_asset_id,purpose,sort_order,created_at) VALUES ($1,$2,$3,'gallery',0,$4)`, mediaID, validPOI, uuid.New(), now)
	translationID := newID(poi.FamilyPOITranslation)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_translations (id,poi_id,locale,field_code,content,created_at,updated_at) VALUES ($1,$2,'zh','name','orphan',$3,$3)`, translationID, uuid.New(), now)
	openingID := newID(poi.FamilyPOIOpeningPeriod)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_opening_periods (id,poi_id,weekday,opens_at,closes_at,crosses_midnight,created_at,updated_at) VALUES ($1,$2,1,'09:00','10:00',false,$3,$3)`, openingID, uuid.New(), now)
	poiMediaID := newID(poi.FamilyPOIMedia)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_media (id,poi_id,media_asset_id,purpose,sort_order,created_at) VALUES ($1,$2,$3,'gallery',0,$4)`, poiMediaID, uuid.New(), validMedia, now)
	mediaTranslationID := newID(poi.FamilyPOIMediaTranslation)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_media_translations (id,poi_media_id,locale,alt_text,created_at,updated_at) VALUES ($1,$2,'zh','orphan',$3,$3)`, mediaTranslationID, uuid.New(), now)
	facilityLinkID := newID(poi.FamilyPOIFacilityLink)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_facility_links (id,poi_id,facility_id,created_at) VALUES ($1,$2,$3,$4)`, facilityLinkID, uuid.New(), validFacility, now)
	embassyID := newID(poi.FamilyPOIEmbassy)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_embassies (id,poi_id,country_code,mission_type,created_at,updated_at) VALUES ($1,$2,'CN','embassy',$3,$3)`, embassyID, validPOI, now)
	statusID := newID(poi.FamilyPOIStatusLog)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_status_log (id,poi_id,action,after_state,request_id,occurred_at) VALUES ($1,$2,'created','{}','orphan',$3)`, statusID, uuid.New(), now)
	mismatchedPublicationID := uuid.New()
	mustExec(t, ctx, pool, `INSERT INTO content.poi_publication_versions (id,poi_id,publication_number,source_poi_version,schema_version,publication_status,city_id,poi_category,sort_order,snapshot,request_id,published_at) VALUES ($1,$2,1,1,1,'online',$3,'attraction',0,'{}','mismatched-current',$4)`, mismatchedPublicationID, validPOI, validCityID, now)
	currentPublicationID := newID(poi.FamilyCurrentPublication)
	mustExec(t, ctx, pool, `INSERT INTO content.pois (id,city_id,poi_category,status,version,current_publication_id,created_at,updated_at) VALUES ($1,$2,'attraction','online',1,$3,$4,$4)`, currentPublicationID, validCityID, mismatchedPublicationID, now)
	publicationID := newID(poi.FamilyPublicationPOI)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_publication_versions (id,poi_id,publication_number,source_poi_version,schema_version,publication_status,city_id,poi_category,sort_order,snapshot,request_id,published_at) VALUES ($1,$2,1,1,1,'online',$3,'attraction',0,'{}','orphan',$4)`, publicationID, uuid.New(), validCityID, now)
	publicationCityID := newID(poi.FamilyPublicationCity)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_publication_versions (id,poi_id,publication_number,source_poi_version,schema_version,publication_status,city_id,poi_category,sort_order,snapshot,request_id,published_at) VALUES ($1,$2,2,1,1,'offline',$3,'attraction',0,'{}','orphan-city',$4)`, publicationCityID, validPOI, uuid.New(), now)
	batchID := newID(poi.FamilyImportBatchSource)
	ids[poi.FamilyImportJob] = append(ids[poi.FamilyImportJob], batchID)
	wrongJobID := uuid.New()
	mustExec(t, ctx, pool, `INSERT INTO platform.jobs (id,kind,dedupe_key,payload,status,max_attempts,available_at,created_at,updated_at) VALUES ($1,'future.job',$2,'{}','pending',1,$3,$3,$3)`, wrongJobID, wrongJobID.String(), now)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_import_batches (id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,source_timezone,parser_version,normalizer_version,matcher_version,source_batch_id,job_id,status,version,created_at,updated_at) VALUES ($1,'k','f','9393939393939393939393939393939393939393939393939393939393939393',1,'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet','crawler_spreadsheet','unverified','UTC','v1','v1','v1',$2,$3,'uploaded',1,$4,$4)`, batchID, uuid.New(), wrongJobID, now)
	crossBatchID, crossJobID := newID(poi.FamilyImportJob), newID(poi.FamilyProcessJobBatch)
	mustExec(t, ctx, pool, `INSERT INTO platform.jobs (id,kind,dedupe_key,payload,status,max_attempts,available_at,created_at,updated_at) VALUES ($1,'poi_import.process',$2,'{}','pending',1,$3,$3,$3)`, crossJobID, uuid.NewString()+":v1", now)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_import_batches (id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,source_timezone,parser_version,normalizer_version,matcher_version,job_id,status,version,created_at,updated_at) VALUES ($1,'cross','cross.xlsx','9696969696969696969696969696969696969696969696969696969696969696',1,'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet','crawler_spreadsheet','unverified','UTC','v1','v1','v1',$2,'uploaded',1,$3,$3)`, crossBatchID, crossJobID, now)
	for _, payload := range []string{`{}`, `{"batchId":"` + uuid.NewString() + `","parserVersion":"v1"}`} {
		payloadBatchID, payloadJobID := newID(poi.FamilyImportJob), newID(poi.FamilyProcessJobBatch)
		mustExec(t, ctx, pool, `INSERT INTO platform.jobs (id,kind,dedupe_key,payload,status,max_attempts,available_at,created_at,updated_at) VALUES ($1,'poi_import.process',$2,$3,'pending',1,$4,$4,$4)`, payloadJobID, payloadBatchID.String()+":v1", payload, now)
		payloadHash := strings.Repeat(strings.ReplaceAll(payloadBatchID.String(), "-", ""), 2)
		mustExec(t, ctx, pool, `INSERT INTO content.poi_import_batches (id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,source_timezone,parser_version,normalizer_version,matcher_version,job_id,status,version,created_at,updated_at) VALUES ($1,$2,$3,$4,1,'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet','crawler_spreadsheet','unverified','UTC','v1','v1','v1',$5,'uploaded',1,$6,$6)`, payloadBatchID, "payload/"+payloadBatchID.String(), payloadBatchID.String()+".xlsx", payloadHash, payloadJobID, now)
	}
	orphanProcessJobID := newID(poi.FamilyProcessJobBatch)
	mustExec(t, ctx, pool, `INSERT INTO platform.jobs (id,kind,dedupe_key,payload,status,max_attempts,available_at,created_at,updated_at) VALUES ($1,'poi_import.process',$2,'{}','pending',1,$3,$3,$3)`, orphanProcessJobID, uuid.NewString()+":v1", now)
	validBatch := uuid.New()
	mustExec(t, ctx, pool, `INSERT INTO content.poi_import_batches (id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,source_timezone,parser_version,normalizer_version,matcher_version,status,version,created_at,updated_at) VALUES ($1,'k2','f2','9494949494949494949494949494949494949494949494949494949494949494',1,'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet','crawler_spreadsheet','unverified','UTC','v1','v1','v1','ready_for_review',1,$2,$2)`, validBatch, now)
	brokenRecordBatchID := newID(poi.FamilyImportRecordBatch)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_import_records (id,batch_id,row_number,raw_payload,normalization_version,status,version,created_at,updated_at) VALUES ($1,$2,1,'{}','v1','unmatched',1,$3,$3)`, brokenRecordBatchID, uuid.New(), now)
	brokenRecordPOIID := newID(poi.FamilyImportRecordPOI)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_import_records (id,batch_id,row_number,raw_payload,normalization_version,status,final_decision,linked_poi_id,decided_by_id,decided_at,version,created_at,updated_at) VALUES ($1,$2,2,'{}','v1','link_existing','link_existing',$3,$4,$5,1,$5,$5)`, brokenRecordPOIID, validBatch, uuid.New(), uuid.New(), now)
	validRecord := uuid.New()
	mustExec(t, ctx, pool, `INSERT INTO content.poi_import_records (id,batch_id,row_number,raw_payload,normalization_version,status,version,created_at,updated_at) VALUES ($1,$2,3,'{}','v1','unmatched',1,$3,$3)`, validRecord, validBatch, now)
	matchRecordID := newID(poi.FamilyImportMatchRecord)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_import_matches (id,record_id,poi_id,matcher_version,score,reason_codes,candidate_rank,created_at) VALUES ($1,$2,$3,'v1',0.5,ARRAY['NAME_EXACT'],1,$4)`, matchRecordID, uuid.New(), validPOI, now)
	matchPOIID := newID(poi.FamilyImportMatchPOI)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_import_matches (id,record_id,poi_id,matcher_version,score,reason_codes,candidate_rank,created_at) VALUES ($1,$2,$3,'v1',0.5,ARRAY['NAME_EXACT'],2,$4)`, matchPOIID, validRecord, uuid.New(), now)
	deletedPOI, deletedMatchID := uuid.New(), uuid.New()
	mustExec(t, ctx, pool, `INSERT INTO content.pois (id,city_id,poi_category,status,version,deleted_by_id,deleted_at,created_at,updated_at) VALUES ($1,$2,'restaurant','offline',1,$3,$4,$4,$4)`, deletedPOI, validCityID, uuid.New(), now)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_import_matches (id,record_id,poi_id,matcher_version,score,reason_codes,candidate_rank,created_at) VALUES ($1,$2,$3,'deleted-target',0.5,ARRAY['NAME_EXACT'],1,$4)`, deletedMatchID, validRecord, deletedPOI, now)
	changeRecordID := newID(poi.FamilyImportChangeRecord)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_import_field_changes (id,record_id,poi_id,field_code,current_value,suggested_value,suggestion_version,source_poi_version,created_at) VALUES ($1,$2,$3,'name','{}','{}',1,1,$4)`, changeRecordID, uuid.New(), validPOI, now)
	changePOIID := newID(poi.FamilyImportChangePOI)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_import_field_changes (id,record_id,poi_id,field_code,current_value,suggested_value,suggestion_version,source_poi_version,created_at) VALUES ($1,$2,$3,'address','{}','{}',1,1,$4)`, changePOIID, validRecord, uuid.New(), now)
	outboxID := newID(poi.FamilyOutboxAggregate)
	mustExec(t, ctx, pool, `INSERT INTO platform.outbox_events (id,event_kind,aggregate_kind,aggregate_id,payload,occurred_at,created_at) VALUES ($1,'content.poi.published','poi',$2,'{}',$3,$3),($4,'future.event','future.aggregate',$5,'{}',$3,$3)`, outboxID, uuid.New(), now, uuid.New(), uuid.New())
	actorID := newID(poi.FamilyActorReference)
	mustExec(t, ctx, pool, `INSERT INTO content.poi_status_log (id,poi_id,actor_id,actor_name,action,after_state,request_id,occurred_at) VALUES ($1,$2,$3,NULL,'updated','{}','actor-pair',$4)`, actorID, validPOI, uuid.New(), now)
	mustExec(t, ctx, pool, `INSERT INTO platform.audit_log (id,actor_id,actor_name,action,object_kind,object_id,after_state,request_id,occurred_at) VALUES ($1,$2,'known actor','future.action','future_object',$3,'{}','unknown-kind',$4)`, uuid.New(), uuid.New(), uuid.New(), now)
	return ids
}

func mustExec(t testing.TB, ctx context.Context, pool *pgxpool.Pool, query string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(ctx, query, args...); err != nil {
		t.Fatalf("inject reference orphan: %v", err)
	}
}
