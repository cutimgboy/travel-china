package postgres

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

func TestReferenceStoreFindsEverySupportedFamilyWithoutGuessingUnknownKinds(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool := migratedPOIPool(t, ctx)
	store := NewReferenceStore(pool)
	reconciler := poi.NewReferenceReconciler(store, 3)

	normal, err := reconciler.Reconcile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if normal.Total != 0 {
		t.Fatalf("normal fixture orphan report = %#v", normal)
	}
	expected := injectReferenceOrphans(t, ctx, pool)
	report, err := reconciler.Reconcile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.Total != int64(len(expected)) || len(report.Families) != len(expected) {
		t.Fatalf("orphan totals = total:%d families:%d, want %d/%d; report=%#v", report.Total, len(report.Families), len(expected), len(expected), report)
	}
	for _, finding := range report.Families {
		want, ok := expected[finding.Family]
		if !ok {
			t.Fatalf("unexpected family %#v", finding)
		}
		if finding.Count != 1 || len(finding.SampleIDs) != 1 || finding.SampleIDs[0] != want {
			t.Fatalf("family %s = %#v, want one sample %s", finding.Family, finding, want)
		}
		delete(expected, finding.Family)
	}
	if len(expected) != 0 {
		t.Fatalf("missing families = %#v", expected)
	}
	assertSoftDeletedTargetsAreInvalid(t, ctx, pool, reconciler, validFamilySamples(report))
}

func validFamilySamples(report poi.OrphanReport) map[poi.OrphanFamily]uuid.UUID {
	result := make(map[poi.OrphanFamily]uuid.UUID, len(report.Families))
	for _, finding := range report.Families {
		if len(finding.SampleIDs) != 0 {
			result[finding.Family] = finding.SampleIDs[0]
		}
	}
	return result
}

func assertSoftDeletedTargetsAreInvalid(t testing.TB, ctx context.Context, pool *pgxpool.Pool, reconciler *poi.ReferenceReconciler, existing map[poi.OrphanFamily]uuid.UUID) {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Microsecond)
	deletedCity, citySource, actor := uuid.New(), uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.cities (id,code,country_code,timezone,status,version,deleted_by_id,created_at,updated_at,deleted_at) VALUES ($1,$2,'CN','UTC','offline',1,$3,$4,$4,$4)`, deletedCity, "deleted_"+strings.ReplaceAll(deletedCity.String(), "-", ""), actor, now); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO content.pois (id,city_id,poi_category,status,version,created_at,updated_at) VALUES ($1,$2,'attraction','draft',1,$3,$3)`, citySource, deletedCity, now); err != nil {
		t.Fatal(err)
	}
	deletedMedia, mediaSource := uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO platform.media_assets (id,storage_key,mime_type,byte_size,sha256,rights_status,publication_status,processing_status,version,deleted_by_id,created_at,updated_at,deleted_at) VALUES ($1,$2,'image/png',1,$3,'pending','private','ready',1,$4,$5,$5,$5)`, deletedMedia, "deleted/"+deletedMedia.String(), strings.Repeat("a", 64), actor, now); err != nil {
		t.Fatal(err)
	}
	validPOI := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.pois (id,city_id,poi_category,status,version,created_at,updated_at) VALUES ($1,$2,'attraction','draft',1,$3,$3)`, validPOI, testShenzhenID, now); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_media (id,poi_id,media_asset_id,purpose,sort_order,created_at) VALUES ($1,$2,$3,'gallery',0,$4)`, mediaSource, validPOI, deletedMedia, now); err != nil {
		t.Fatal(err)
	}
	report, err := reconciler.Reconcile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, finding := range report.Families {
		switch finding.Family {
		case poi.FamilyCity:
			if finding.Count != 2 || !containsUUID(finding.SampleIDs, citySource) || !containsUUID(finding.SampleIDs, existing[poi.FamilyCity]) {
				t.Fatalf("soft-deleted city finding = %#v", finding)
			}
		case poi.FamilyMedia:
			if finding.Count != 2 || !containsUUID(finding.SampleIDs, mediaSource) || !containsUUID(finding.SampleIDs, existing[poi.FamilyMedia]) {
				t.Fatalf("soft-deleted media finding = %#v", finding)
			}
		}
	}
}

func containsUUID(values []uuid.UUID, target uuid.UUID) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func injectReferenceOrphans(t testing.TB, ctx context.Context, pool *pgxpool.Pool) map[poi.OrphanFamily]uuid.UUID {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Microsecond)
	ids := make(map[poi.OrphanFamily]uuid.UUID)
	newID := func(family poi.OrphanFamily) uuid.UUID {
		id := uuid.New()
		ids[family] = id
		return id
	}
	validPOI := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.pois (id,city_id,poi_category,status,version,created_at,updated_at) VALUES ($1,$2,'attraction','draft',1,$3,$3)`, validPOI, testShenzhenID, now); err != nil {
		t.Fatal(err)
	}
	var validMedia, validFacility uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT id FROM platform.media_assets ORDER BY id LIMIT 1`).Scan(&validMedia); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT id FROM content.poi_facilities ORDER BY id LIMIT 1`).Scan(&validFacility); err != nil {
		t.Fatal(err)
	}
	insertPOI := func(family poi.OrphanFamily, category, column string) {
		id := newID(family)
		query := fmt.Sprintf(`INSERT INTO content.pois (id,city_id,poi_category,status,version,%s,created_at,updated_at) VALUES ($1,$2,$3,'draft',1,$4,$5,$5)`, column)
		if _, err := pool.Exec(ctx, query, id, testShenzhenID, category, uuid.New(), now); err != nil {
			t.Fatalf("insert %s orphan: %v", family, err)
		}
	}
	cityID := newID(poi.FamilyCity)
	if _, err := pool.Exec(ctx, `INSERT INTO content.pois (id,city_id,poi_category,status,version,created_at,updated_at) VALUES ($1,$2,'attraction','draft',1,$3,$3)`, cityID, uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	crossTypeID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_types (id,poi_category,code,created_at,updated_at) VALUES ($1,'museum',$2,$3,$3)`, crossTypeID, "cross_type_"+strings.ReplaceAll(crossTypeID.String(), "-", ""), now); err != nil {
		t.Fatal(err)
	}
	typePOIID := newID(poi.FamilyDictionaryType)
	if _, err := pool.Exec(ctx, `INSERT INTO content.pois (id,city_id,poi_category,status,version,sub_type_id,created_at,updated_at) VALUES ($1,$2,'attraction','draft',1,$3,$4,$4)`, typePOIID, testShenzhenID, crossTypeID, now); err != nil {
		t.Fatal(err)
	}
	insertPOI(poi.FamilyDictionaryCuisine, "restaurant", "cuisine_id")
	insertPOI(poi.FamilyDictionaryShoppingType, "shopping", "shopping_type_id")
	insertPOI(poi.FamilyDictionaryExperienceCategory, "experience", "experience_category_id")
	dictionaryTranslationID := newID(poi.FamilyDictionaryTranslation)
	if _, err := pool.Exec(ctx, `INSERT INTO content.dictionary_translations (id,dictionary_kind,dictionary_item_id,locale,name,created_at,updated_at) VALUES ($1,'type',$2,'zh','orphan',$3,$3)`, dictionaryTranslationID, uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	facilityDictionaryID := newID(poi.FamilyDictionaryFacility)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_facility_links (id,poi_id,facility_id,created_at) VALUES ($1,$2,$3,$4)`, facilityDictionaryID, validPOI, uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	mediaID := newID(poi.FamilyMedia)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_media (id,poi_id,media_asset_id,purpose,sort_order,created_at) VALUES ($1,$2,$3,'gallery',0,$4)`, mediaID, validPOI, uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	translationID := newID(poi.FamilyPOITranslation)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_translations (id,poi_id,locale,field_code,content,created_at,updated_at) VALUES ($1,$2,'zh','name','orphan',$3,$3)`, translationID, uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	openingID := newID(poi.FamilyPOIOpeningPeriod)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_opening_periods (id,poi_id,weekday,opens_at,closes_at,crosses_midnight,created_at,updated_at) VALUES ($1,$2,1,'09:00','10:00',false,$3,$3)`, openingID, uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	poiMediaID := newID(poi.FamilyPOIMedia)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_media (id,poi_id,media_asset_id,purpose,sort_order,created_at) VALUES ($1,$2,$3,'gallery',0,$4)`, poiMediaID, uuid.New(), validMedia, now); err != nil {
		t.Fatal(err)
	}
	mediaTranslationID := newID(poi.FamilyPOIMediaTranslation)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_media_translations (id,poi_media_id,locale,alt_text,created_at,updated_at) VALUES ($1,$2,'zh','orphan',$3,$3)`, mediaTranslationID, uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	facilityLinkID := newID(poi.FamilyPOIFacilityLink)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_facility_links (id,poi_id,facility_id,created_at) VALUES ($1,$2,$3,$4)`, facilityLinkID, uuid.New(), validFacility, now); err != nil {
		t.Fatal(err)
	}
	embassyID := newID(poi.FamilyPOIEmbassy)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_embassies (id,poi_id,country_code,mission_type,created_at,updated_at) VALUES ($1,$2,'CN','embassy',$3,$3)`, embassyID, validPOI, now); err != nil {
		t.Fatal(err)
	}
	statusID := newID(poi.FamilyPOIStatusLog)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_status_log (id,poi_id,action,after_state,request_id,occurred_at) VALUES ($1,$2,'created','{}','orphan',$3)`, statusID, uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	mismatchedPublicationID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_publication_versions (id,poi_id,publication_number,source_poi_version,schema_version,publication_status,city_id,poi_category,sort_order,snapshot,request_id,published_at) VALUES ($1,$2,1,1,1,'online',$3,'attraction',0,'{}','mismatched-current',$4)`, mismatchedPublicationID, validPOI, testShenzhenID, now); err != nil {
		t.Fatal(err)
	}
	currentPublicationID := newID(poi.FamilyCurrentPublication)
	if _, err := pool.Exec(ctx, `INSERT INTO content.pois (id,city_id,poi_category,status,version,current_publication_id,created_at,updated_at) VALUES ($1,$2,'attraction','online',1,$3,$4,$4)`, currentPublicationID, testShenzhenID, mismatchedPublicationID, now); err != nil {
		t.Fatal(err)
	}
	publicationID := newID(poi.FamilyPublicationPOI)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_publication_versions (id,poi_id,publication_number,source_poi_version,schema_version,publication_status,city_id,poi_category,sort_order,snapshot,request_id,published_at) VALUES ($1,$2,1,1,1,'online',$3,'attraction',0,'{}','orphan',$4)`, publicationID, uuid.New(), testShenzhenID, now); err != nil {
		t.Fatal(err)
	}
	publicationCityID := newID(poi.FamilyPublicationCity)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_publication_versions (id,poi_id,publication_number,source_poi_version,schema_version,publication_status,city_id,poi_category,sort_order,snapshot,request_id,published_at) VALUES ($1,$2,2,1,1,'offline',$3,'attraction',0,'{}','orphan-city',$4)`, publicationCityID, validPOI, uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	batchID := newID(poi.FamilyImportBatchSource)
	ids[poi.FamilyImportJob] = batchID
	wrongJobID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO platform.jobs (id,kind,dedupe_key,payload,status,max_attempts,available_at,created_at,updated_at) VALUES ($1,'future.job',$2,'{}','pending',1,$3,$3,$3)`, wrongJobID, wrongJobID.String(), now); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_batches (id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,source_timezone,parser_version,normalizer_version,matcher_version,source_batch_id,job_id,status,version,created_at,updated_at) VALUES ($1,'k','f','9393939393939393939393939393939393939393939393939393939393939393',1,'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet','crawler_spreadsheet','unverified','UTC','v1','v1','v1',$2,$3,'uploaded',1,$4,$4)`, batchID, uuid.New(), wrongJobID, now); err != nil {
		t.Fatal(err)
	}
	validBatch := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_batches (id,storage_key,original_filename,file_sha256,file_size,mime_type,source_kind,trust_level,source_timezone,parser_version,normalizer_version,matcher_version,status,version,created_at,updated_at) VALUES ($1,'k2','f2','9494949494949494949494949494949494949494949494949494949494949494',1,'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet','crawler_spreadsheet','unverified','UTC','v1','v1','v1','ready_for_review',1,$2,$2)`, validBatch, now); err != nil {
		t.Fatal(err)
	}
	brokenRecordBatchID := newID(poi.FamilyImportRecordBatch)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_records (id,batch_id,row_number,raw_payload,normalization_version,status,version,created_at,updated_at) VALUES ($1,$2,1,'{}','v1','unmatched',1,$3,$3)`, brokenRecordBatchID, uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	brokenRecordPOIID := newID(poi.FamilyImportRecordPOI)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_records (id,batch_id,row_number,raw_payload,normalization_version,status,final_decision,linked_poi_id,decided_by_id,decided_at,version,created_at,updated_at) VALUES ($1,$2,2,'{}','v1','link_existing','link_existing',$3,$4,$5,1,$5,$5)`, brokenRecordPOIID, validBatch, uuid.New(), uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	validRecord := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_records (id,batch_id,row_number,raw_payload,normalization_version,status,version,created_at,updated_at) VALUES ($1,$2,3,'{}','v1','unmatched',1,$3,$3)`, validRecord, validBatch, now); err != nil {
		t.Fatal(err)
	}
	matchRecordID := newID(poi.FamilyImportMatchRecord)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_matches (id,record_id,poi_id,matcher_version,score,reason_codes,candidate_rank,created_at) VALUES ($1,$2,$3,'v1',0.5,ARRAY['NAME_EXACT'],1,$4)`, matchRecordID, uuid.New(), validPOI, now); err != nil {
		t.Fatal(err)
	}
	matchPOIID := newID(poi.FamilyImportMatchPOI)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_matches (id,record_id,poi_id,matcher_version,score,reason_codes,candidate_rank,created_at) VALUES ($1,$2,$3,'v1',0.5,ARRAY['NAME_EXACT'],2,$4)`, matchPOIID, validRecord, uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	changeRecordID := newID(poi.FamilyImportChangeRecord)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_field_changes (id,record_id,poi_id,field_code,current_value,suggested_value,suggestion_version,source_poi_version,created_at) VALUES ($1,$2,$3,'name','{}','{}',1,1,$4)`, changeRecordID, uuid.New(), validPOI, now); err != nil {
		t.Fatal(err)
	}
	changePOIID := newID(poi.FamilyImportChangePOI)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_import_field_changes (id,record_id,poi_id,field_code,current_value,suggested_value,suggestion_version,source_poi_version,created_at) VALUES ($1,$2,$3,'address','{}','{}',1,1,$4)`, changePOIID, validRecord, uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	outboxID := newID(poi.FamilyOutboxAggregate)
	if _, err := pool.Exec(ctx, `INSERT INTO platform.outbox_events (id,event_kind,aggregate_kind,aggregate_id,payload,occurred_at,created_at) VALUES ($1,'content.poi.published','poi',$2,'{}',$3,$3),($4,'future.event','future.aggregate',$5,'{}',$3,$3)`, outboxID, uuid.New(), now, uuid.New(), uuid.New()); err != nil {
		t.Fatal(err)
	}
	actorID := newID(poi.FamilyActorReference)
	if _, err := pool.Exec(ctx, `INSERT INTO content.poi_status_log (id,poi_id,actor_id,actor_name,action,after_state,request_id,occurred_at) VALUES ($1,$2,$3,NULL,'updated','{}','actor-pair',$4)`, actorID, validPOI, uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO platform.audit_log (id,actor_id,actor_name,action,object_kind,object_id,after_state,request_id,occurred_at) VALUES ($1,$2,'known actor','future.action','future_object',$3,'{}','unknown-kind',$4)`, uuid.New(), uuid.New(), uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	return ids
}
