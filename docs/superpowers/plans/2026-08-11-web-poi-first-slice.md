# Web POI First Slice Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver a production Web shell, 13-locale POI list, and canonical POI detail backed by the published Go Public API, while allowing real crawler content to arrive after development starts.

**Architecture:** OpenAPI remains the only HTTP contract. PostgreSQL migrations and sqlc feed an enriched Go public-read record; the public transport maps it to dedicated delivery DTOs; `@travel-china/api-client` generates the TypeScript protocol client; a deep `features/poi` Module maps generated DTOs into stable page models. Synthetic content is confined to development seeds, test adapters, and the Playwright fixture process.

**Tech Stack:** PostgreSQL 16/PostGIS, Goose, sqlc, Go, Chi, oapi-codegen, OpenAPI 3.0, Orval, TypeScript 6, Next.js 16.3 App Router, React 19.2, next-intl 4.13.6, Tailwind CSS 4, Vitest 4, Testing Library, Playwright 1.62.

## Global Constraints

- OpenAPI is the only HTTP Interface source; edit `contracts/openapi` first and regenerate Go and TypeScript outputs with `./scripts/generate-api.sh`.
- `packages/api-client` contains generated protocol types/functions, fetch Adapters, and uniform HTTP error parsing only; page models, React code, and business rules stay in `apps/web/features/poi`.
- Browser and Next.js code never access PostgreSQL, object-storage management endpoints, or storage keys directly.
- Public reads expose only the current online POI publication, online city references, approved localized names, and media that are public, rights-cleared, ready, and not deleted.
- POI categories remain exactly `attraction`, `restaurant`, `museum`, `shopping`, `experience`, and `embassy`; hotel and transportation hub never enter POI models.
- Web route locales remain exactly `en`, `zh-CN`, `zh-TW`, `ja`, `ko`, `vi`, `th`, `ms`, `fr`, `it`, `id`, `ru`, and `pt`; only `zh-CN` maps to Public API locale `zh`.
- Public routes are exactly `/{locale}/pois` and `/{locale}/pois/{slug}-{uuid}`; UUID identifies the record and stale slugs redirect to the current canonical URL.
- Public GET requests use a statically analyzable 300-second Next.js revalidation value; this slice does not claim publication-event cache invalidation.
- Synthetic POIs and city names may be used only by the development seed, test Adapter, or test fixture process. Production failures never fall back to them.
- `/Users/zhengwei/Downloads/旅迹中国` is the approved visual, interaction, and static-asset reference for the Web UI. Match its header rhythm, China-red palette (`#C41E3A`), typography, spacing, responsive breakpoints, cards, gallery, content panels, and hover/focus behavior while reimplementing them in the current Next.js architecture; never copy its routing, state, Supabase, mock-data, or service implementation.
- For this slice, use the prototype's `src/components/layout/Header.tsx` for the in-scope shell treatment, `src/pages/Cities.tsx` plus `src/components/map/PoiCard.tsx` for the POI-list visual language, and `src/pages/POIDetail.tsx` for POI-detail composition. Omit prototype controls that this plan explicitly excludes instead of rendering inert placeholders.
- The existing React/Vite-era city fixture route is reference material, not an implementation baseline; remove its production route when the POI shell replaces it.
- Do not add Redis, a broker, a media proxy, a Next.js business Route Handler, a global store, search, maps, accounts, favorites, consultation, commerce, city CRUD, or city pages.
- Every implementation commit includes `Task-ID: web-poi/01-build-web-poi-first-slice`.

---

## File Structure

### Contract and backend

- `contracts/openapi/public-v1.yaml`: owns dedicated Public POI delivery schemas and public operations.
- `contracts/openapi/common.yaml`: retains shared primitives and Admin POI schemas; do not turn the dedicated public DTOs into shared Admin types.
- `backend/tests/contract/openapi_test.go`: proves the public operations expose the dedicated closed DTOs and six-category discriminated union.
- `db/migrations/00011_city_translations.sql`: owns the minimal city-name translation structure after integration with the Worker replay migration.
- `db/seeds/dev/00001_shenzhen_and_media.sql`: owns approved 13-locale Shenzhen names and the existing synthetic public media record.
- `backend/internal/content/poi/model.go`: owns enriched public-read facts independent of HTTP types.
- `backend/internal/content/queries/poi_public_read.sql`: selects the immutable POI publication plus public city, dictionary, facility, and media facts.
- `backend/internal/content/postgres/public_read_repository.go`: decodes and validates SQL rows into `poi.PublicPOI`.
- `backend/internal/content/postgres/public_read_repository_test.go`: proves publication isolation, localized references, media governance, filtering, and pagination against PostGIS.
- `backend/internal/transport/http/publicapi/media_url.go`: owns the internal `PublicMediaURLResolver` seam and controlled base-URL Adapter.
- `backend/internal/transport/http/publicapi/mapper.go`: maps the enriched public-read fact to dedicated generated public DTOs.
- `backend/internal/transport/http/publicapi/handler.go`: owns locale/query/error HTTP orchestration only.
- `backend/internal/bootstrap/config.go`: owns `PUBLIC_MEDIA_BASE_URL` validation.
- `backend/internal/bootstrap/api.go`: injects the production media URL Adapter into the public handler.
- `backend/gen/publicapi/**`, `packages/api-client/src/generated/public/**`: generated outputs; regenerate, never hand-edit.

### Web

- `apps/web/lib/i18n/locales.ts`: owns route locale validation and Web-to-Public locale mapping.
- `apps/web/lib/i18n/routing.ts`: owns next-intl routing configuration and locale-aware navigation helpers.
- `apps/web/lib/i18n/request.ts`: loads the exact locale catalog and rejects unsupported route locales.
- `apps/web/messages/*.json`: owns UI copy for all 13 route locales; dynamic POI/city content remains in the database.
- `apps/web/proxy.ts`: performs Accept-Language negotiation and always-prefixed locale routing.
- `apps/web/app/[locale]/layout.tsx`: owns `<html lang>`, UI catalog provider, shell, and static locale params.
- `apps/web/features/web-shell/web-shell.tsx`: renders only the brand, current POI navigation, and locale switcher.
- `apps/web/public/icons/logo.svg`, `apps/web/public/icons/logo-white.svg`: approved brand assets copied from the prototype without modification.
- `apps/web/features/poi/model.ts`: owns the small `PoiReader` Interface and page models.
- `apps/web/features/poi/slug.ts`: owns Unicode slug and trailing UUID behavior.
- `apps/web/features/poi/query.ts`: owns strict URL query parsing/serialization.
- `apps/web/features/poi/http-adapter.ts`: is the production Adapter over generated `@travel-china/api-client` operations.
- `apps/web/features/poi/testing/in-memory-adapter.ts`: is a test-only Adapter that satisfies the same `PoiReader` Interface.
- `apps/web/features/poi/poi-list.tsx`, `poi-detail.tsx`: render page models and explicit states without generated DTO knowledge.
- `apps/web/app/[locale]/pois/**`: owns App Router composition, loading/error/not-found states, redirects, and Metadata.
- `backend/cmd/web-poi-test-fixture/main.go`: starts an ephemeral PostGIS database, real Go Public API, synthetic published POIs, public media, and test-only reset/offline controls for Playwright.
- `apps/web/tests/poi-visual.spec.ts`, `apps/web/tests/poi-smoke.spec.ts`: own visual baselines and real Public API browser smoke.

---

### Task 1: Define Dedicated Public POI Delivery Contracts

**Files:**
- Modify: `contracts/openapi/public-v1.yaml`
- Modify: `backend/tests/contract/openapi_test.go`
- Regenerate: `backend/gen/publicapi/**`
- Regenerate: `packages/api-client/src/generated/public/**`

**Interfaces:**
- Consumes: shared `Locale`, `PoiCategory`, `GeoPoint`, `MoneyCNY`, `PoiOpeningPeriod`, `Phone`, `PriceRange`, and `MissionType` schemas from `common.yaml`.
- Produces: generated `PublicPoiSummary`, `PublicPoiDetail`, `PublicPoiSummaryPage`, `PublicPoiMedia`, `PublicCityReference`, `PublicNamedReference`, and six public category-detail variants.

- [ ] **Step 1: Write the failing public contract test**

Add a `TestPublicPOIUsesDedicatedDeliverySchemas` test that asserts:

```go
func TestPublicPOIUsesDedicatedDeliverySchemas(t *testing.T) {
	contract := loadContract(t, "public-v1.yaml")
	list := contract.Paths.Value("/api/v1/pois").Get.Responses.Value("200").Value.Content.Get("application/json").Schema
	detail := contract.Paths.Value("/api/v1/pois/{poiId}").Get.Responses.Value("200").Value.Content.Get("application/json").Schema
	if list.Ref != "./common.yaml#/components/schemas/PoiSummaryPage" && list.Ref != "#/components/schemas/PublicPoiSummaryPage" {
		t.Fatalf("list response ref = %q", list.Ref)
	}
	if list.Ref != "#/components/schemas/PublicPoiSummaryPage" {
		t.Fatalf("list still uses shared Admin DTO: %q", list.Ref)
	}
	if detail.Ref != "#/components/schemas/PublicPoiDetail" {
		t.Fatalf("detail response ref = %q", detail.Ref)
	}
	for _, name := range []string{
		"PublicPoiSummary", "PublicPoiDetail", "PublicPoiMedia",
		"PublicCityReference", "PublicNamedReference",
	} {
		assertClosedObject(t, name, schemaValue(t, contract, name))
	}
}
```

Extend the existing enum/shape assertions so `PublicPoiCategoryDetails` has exactly six one-of mappings with a `category` discriminator and every concrete variant is closed. Assert `PublicPoiMedia` has no `storageKey`, `objectKey`, or translation array.

- [ ] **Step 2: Run the contract test and verify RED**

Run: `cd backend && go test ./tests/contract -run TestPublicPOIUsesDedicatedDeliverySchemas -count=1`

Expected: FAIL because the operations still reference `PoiSummaryPage` and `PoiDetail`, and the dedicated schemas do not exist.

- [ ] **Step 3: Add the dedicated public schemas**

Define the following closed schemas inside `public-v1.yaml` and point the two `200` responses at them:

```yaml
PublicCityReference:
  type: object
  additionalProperties: false
  required: [id, name]
  properties:
    id: {type: string, format: uuid}
    name: {type: string, minLength: 1, maxLength: 300}
PublicNamedReference:
  type: object
  additionalProperties: false
  required: [id, code, name]
  properties:
    id: {type: string, format: uuid}
    code: {type: string, minLength: 1, maxLength: 100}
    name: {type: string, minLength: 1, maxLength: 300}
PublicPoiMedia:
  type: object
  additionalProperties: false
  required: [mediaAssetId, purpose, sortOrder, url, altText]
  properties:
    mediaAssetId: {type: string, format: uuid}
    purpose: {type: string, enum: [cover, gallery]}
    sortOrder: {type: integer, format: int32, minimum: 0}
    url: {type: string, format: uri, maxLength: 2000}
    width: {type: integer, minimum: 1}
    height: {type: integer, minimum: 1}
    altText: {type: string, minLength: 1, maxLength: 500}
```

`PublicPoiSummary` must require `id`, `objectKind`, `poiCategory`, `locale`, `name`, `city`, `sortOrder`, and `updatedAt`; allow optional `summary`, `address`, `location`, `referencePrice`, and `cover`. `PublicPoiDetail` repeats those delivery fields and additionally requires `description`, `seoTitle`, `seoDescription`, `openingPeriods`, `media`, `facilities`, and `categoryDetails`; it allows optional `phone`, `bestTimeToVisit`, `tips`, `freePolicy`, and `collectionHighlights`. It returns only the actual matched locale and never returns `status`, working version, all translations, or storage keys.

Define `PublicPoiCategoryDetails` with a discriminator on `category` and six closed variants. Attraction/museum/shopping/experience use a localized `PublicNamedReference`; restaurant uses localized `cuisine`; embassy retains public contact fields. Keep IDs in named references for stable filtering, but do not require callers to display raw IDs.

- [ ] **Step 4: Run contract validation and verify GREEN**

Run: `cd backend && go test ./tests/contract -count=1`

Expected: PASS with the dedicated public schema assertions and the existing public/admin isolation assertions.

- [ ] **Step 5: Regenerate both protocol sides**

Run: `./scripts/generate-api.sh`

Expected: regenerated Go public types and Orval public models/functions; Admin generated operation types remain semantically unchanged.

- [ ] **Step 6: Prove generated code has no drift**

Run: `make api-check && pnpm --filter @travel-china/api-client typecheck`

Expected: both commands exit 0.

- [ ] **Step 7: Commit the contract slice**

```bash
git add contracts/openapi backend/tests/contract backend/gen/publicapi packages/api-client/src/generated/public
git commit -m "feat(api): define public POI delivery contract" -m "Task-ID: web-poi/01-build-web-poi-first-slice"
```

### Task 2: Add Public City Names and Enrich the PostgreSQL Read Record

**Files:**
- Create: `db/migrations/00011_city_translations.sql`
- Modify: `db/seeds/dev/00001_shenzhen_and_media.sql`
- Modify: `backend/tests/integration/migrations_test.go`
- Modify: `backend/internal/content/poi/model.go`
- Modify: `backend/internal/content/queries/poi_public_read.sql`
- Modify: `backend/internal/content/postgres/public_read_repository.go`
- Modify: `backend/internal/content/postgres/public_read_repository_test.go`
- Regenerate: `backend/internal/content/postgres/dbgen/**`

**Interfaces:**
- Consumes: `poi_publication_versions.snapshot`, `content.cities`, dictionary tables/translations, and `platform.media_assets` governance facts.
- Produces: `poi.PublicPOI` with `City`, `CategoryReference`, `Facilities`, and `MediaAssets` public facts; `PublicPOIStore.Get/List` signatures remain unchanged.

- [ ] **Step 1: Write failing migration assertions**

Extend `TestMigrationsApplyAndRollback` helpers to query `content.city_translations` and assert:

```go
var names int
err := pool.QueryRow(ctx, `
  SELECT count(*)
  FROM content.city_translations
  WHERE city_id = '60000000-0000-5000-8000-000000000001'
    AND publication_status = 'published'
`).Scan(&names)
if err != nil || names != 13 {
	t.Fatalf("published Shenzhen names = %d, err = %v", names, err)
}
```

Also assert a duplicate `(city_id, locale)` and an unsupported locale are rejected, and the Goose down path removes the table.

- [ ] **Step 2: Run migration tests and verify RED**

Run: `cd backend && go test ./tests/integration -run TestMigrations -count=1`

Expected: FAIL because `content.city_translations` does not exist.

- [ ] **Step 3: Create the minimal forward-compatible city translation migration**

Create `00011_city_translations.sql` with this shape and no foreign key:

```sql
-- +goose Up
CREATE TABLE content.city_translations (
    id uuid PRIMARY KEY,
    city_id uuid NOT NULL,
    locale text NOT NULL CHECK (locale IN ('en','zh','zh-TW','ja','ko','vi','th','ms','fr','it','id','ru','pt')),
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 300),
    source_kind text NOT NULL DEFAULT 'manual' CHECK (source_kind IN ('manual','import','machine')),
    publication_status text NOT NULL DEFAULT 'draft' CHECK (publication_status IN ('draft','published')),
    version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
    created_by_id uuid,
    updated_by_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (city_id, locale),
    CHECK (updated_at >= created_at)
);
CREATE INDEX city_translations_city_id_idx ON content.city_translations (city_id);
CREATE INDEX city_translations_public_locale_idx
    ON content.city_translations (locale, city_id)
    WHERE publication_status = 'published';

-- +goose Down
DROP TABLE content.city_translations;
```

The name `publication_status` is intentional: public POI reads must not mistake a newly imported city name for published content. City CRUD and versioned city snapshots remain outside this slice.

- [ ] **Step 4: Seed exactly 13 published Shenzhen names**

Append stable UUID rows for these exact pairs: `en=Shenzhen`, `zh=深圳`, `zh-TW=深圳`, `ja=深圳`, `ko=선전`, `vi=Thâm Quyến`, `th=เซินเจิ้น`, `ms=Shenzhen`, `fr=Shenzhen`, `it=Shenzhen`, `id=Shenzhen`, `ru=Шэньчжэнь`, `pt=Shenzhen`. Set `source_kind='manual'`, `publication_status='published'`, and use `ON CONFLICT (city_id, locale) DO NOTHING`.

- [ ] **Step 5: Write failing public enrichment tests**

Add cases proving:

```go
func TestPublicPOIStoreReturnsOnlyPublishedReferenceAndDeliverableMediaFacts(t *testing.T)
```

The test must publish one complete POI, then assert that `record.City.Names["zh"] == "深圳"`, its snapshot-referenced category dictionary and facilities have localized names, and its referenced media asset exposes `storage_key`, MIME type, width, and height internally. Mutate fixtures to `city.status='offline'`, mark all city translations `draft`, and exercise each invalid media governance state (`private`, `blocked`, `pending`, `failed`, deleted); assert the public record is not returned for an offline city or a city with no published English name, while ineligible media is absent without a fabricated asset.

- [ ] **Step 6: Run the repository test and verify RED**

Run: `cd backend && go test ./internal/content/postgres -run 'TestPublicPOIStoreReturnsOnlyPublishedReferenceAndDeliverableMediaFacts' -count=1`

Expected: FAIL because `PublicPOI` has no enriched facts and the SQL only selects publication metadata/snapshot.

- [ ] **Step 7: Add the internal public-read fact types**

Add these HTTP-independent types to `poi/model.go`:

```go
type PublicCityReference struct {
	ID    uuid.UUID
	Names map[Locale]string
}

type PublicNamedReference struct {
	ID    uuid.UUID
	Code  string
	Names map[Locale]string
}

type PublicMediaAsset struct {
	ID         uuid.UUID
	StorageKey string
	MIMEType   string
	Width      *int32
	Height     *int32
}

type PublicPOI struct {
	POIID             uuid.UUID
	PublicationID     uuid.UUID
	PublicationNumber int64
	Snapshot          SnapshotV1
	City              PublicCityReference
	CategoryReference *PublicNamedReference
	Facilities        []PublicNamedReference
	MediaAssets       map[uuid.UUID]PublicMediaAsset
}
```

- [ ] **Step 8: Enrich each public SQL row without N+1 queries**

Extend both `GetPublicPOI` and `ListPublicPOIs` with correlated JSONB projections that:

- require an online, non-deleted city and at least a published English city name in `city_names`;
- return all published city locale/name pairs as a JSON object so transport applies the same locale fallback as POI content;
- resolve the snapshot-referenced subtype/cuisine/shopping/experience reference and every facility to dictionary code plus translation-name maps;
- return only snapshot-referenced media assets whose rights are `cleared`, publication is `public`, processing is `ready`, and `deleted_at IS NULL`;
- preserve ordering by `sort_order, poi_id` and the existing cursor/filter semantics.

Decode the JSON into private repository row structs, reject invalid/nil IDs and missing required English names, and populate the enriched `PublicPOI`. Do not export SQL-row or JSON helper types.

- [ ] **Step 9: Regenerate sqlc and verify GREEN**

Run: `make sqlc-generate && make sqlc-compile && cd backend && go test ./internal/content/postgres ./tests/integration -count=1`

Expected: PASS, including migration, publication isolation, filters, cursor, corrupt snapshot, reference localization, and media governance.

- [ ] **Step 10: Commit the database/read-record slice**

```bash
git add db/migrations/00011_city_translations.sql db/seeds/dev/00001_shenzhen_and_media.sql backend/tests/integration/migrations_test.go backend/internal/content/poi/model.go backend/internal/content/queries/poi_public_read.sql backend/internal/content/postgres
git commit -m "feat(content): enrich public POI read facts" -m "Task-ID: web-poi/01-build-web-poi-first-slice"
```

### Task 3: Map Public Facts to Delivery DTOs and Controlled Media URLs

**Files:**
- Create: `backend/internal/transport/http/publicapi/media_url.go`
- Create: `backend/internal/transport/http/publicapi/media_url_test.go`
- Modify: `backend/internal/transport/http/publicapi/mapper.go`
- Modify: `backend/internal/transport/http/publicapi/mapper_test.go`
- Modify: `backend/internal/transport/http/publicapi/handler.go`
- Modify: `backend/internal/transport/http/publicapi/handler_test.go`
- Modify: `backend/internal/transport/http/publicapi/test_helpers_test.go`
- Modify: `backend/internal/bootstrap/config.go`
- Modify: `backend/internal/bootstrap/config_test.go`
- Modify: `backend/internal/bootstrap/api.go`
- Modify: `backend/internal/bootstrap/api_test.go`
- Modify: `.env.example`
- Modify: affected public HTTP integration tests under `backend/internal/transport/http/adminapi/`

**Interfaces:**
- Consumes: enriched `poi.PublicPOI` and generated public delivery types from Tasks 1–2.
- Produces: `PublicMediaURLResolver.Resolve(storageKey string) (string, error)` and a `Handler` that emits one localized delivery DTO without internal keys.

- [ ] **Step 1: Write failing media URL Adapter tests**

Test these exact cases:

```go
func TestBaseURLMediaResolverJoinsEscapedStoragePath(t *testing.T) {
	resolver, err := NewBaseURLMediaResolver("https://cdn.example.test/public/")
	if err != nil { t.Fatal(err) }
	got, err := resolver.Resolve("poi/shenzhen cover.webp")
	if err != nil { t.Fatal(err) }
	if got != "https://cdn.example.test/public/poi/shenzhen%20cover.webp" {
		t.Fatalf("url = %q", got)
	}
}
```

Reject credentials, query/fragment base URLs, non-HTTP(S) bases, empty keys, absolute keys, `.`/`..` segments, backslashes, and keys whose escaped result would leave the configured path prefix.

- [ ] **Step 2: Run resolver tests and verify RED**

Run: `cd backend && go test ./internal/transport/http/publicapi -run TestBaseURLMediaResolver -count=1`

Expected: FAIL because the resolver does not exist.

- [ ] **Step 3: Implement the resolver seam**

```go
type PublicMediaURLResolver interface {
	Resolve(storageKey string) (string, error)
}

type BaseURLMediaResolver struct {
	base *url.URL
}

func NewBaseURLMediaResolver(raw string) (*BaseURLMediaResolver, error)
func (r *BaseURLMediaResolver) Resolve(storageKey string) (string, error)
```

Parse and validate the base once at bootstrap. Split the storage key on `/`, validate every segment, apply `url.PathEscape`, and resolve beneath the immutable base path.

- [ ] **Step 4: Write failing localized mapper tests**

Replace shared `PoiSummary/PoiDetail` expectations with dedicated public DTO assertions. The test table must cover all six categories and verify:

- requested locale, then English fallback, with `Content-Language` equal to the actual locale;
- localized city, applicable named reference, and facilities;
- cover/gallery order and URL resolution through a fake resolver;
- ineligible/missing media omitted without failing text rendering;
- one localized content bundle only; no `status`, translations array, or storage key;
- exact structured category variant and optional localized category copy.

- [ ] **Step 5: Run mapper/handler tests and verify RED**

Run: `cd backend && go test ./internal/transport/http/publicapi -count=1`

Expected: FAIL because mapper functions still return shared Admin-oriented DTOs and the handler has no media resolver.

- [ ] **Step 6: Implement the dedicated mapper**

Use these private helpers:

```go
func localizedName(names map[poi.Locale]string, actual poi.Locale) (string, error)
func publicCity(value poi.PublicCityReference, actual poi.Locale) (generated.PublicCityReference, error)
func publicNamedReference(value poi.PublicNamedReference, actual poi.Locale) (generated.PublicNamedReference, error)
func publicMedia(value poi.PublicPOI, actual poi.Locale, resolver PublicMediaURLResolver) ([]generated.PublicPoiMedia, error)
func summaryFromPublicPOI(value poi.PublicPOI, requested poi.Locale, resolver PublicMediaURLResolver) (generated.PublicPoiSummary, poi.Locale, error)
func detailFromPublicPOI(value poi.PublicPOI, requested poi.Locale, resolver PublicMediaURLResolver) (generated.PublicPoiDetail, poi.Locale, error)
```

First determine the POI content's actual locale using the established requested-locale-to-English fallback. Resolve city, named references, facilities, and media alt text in that same actual locale; missing supporting copy is corrupt published data rather than permission to mix languages. Iterate snapshot media order, look up each eligible `MediaAsset` by ID, and call the resolver. Missing asset facts are omitted; corrupt required city/reference data returns an internal mapping error.

- [ ] **Step 7: Wire and validate configuration**

Add `PublicMediaBaseURL string` to `bootstrap.Config`, load `PUBLIC_MEDIA_BASE_URL`, and require an HTTP(S) URL without credentials/query/fragment. Add `PUBLIC_MEDIA_BASE_URL=http://127.0.0.1:18082/media/` to `.env.example`. Change construction to:

```go
resolver, err := publictransport.NewBaseURLMediaResolver(cfg.PublicMediaBaseURL)
if err != nil { return nil, err }
handler := publictransport.NewHandler(store, resolver, slogLocaleFallbackObserver{logger: logger})
```

Update test constructors with a deterministic fake resolver; do not add a production fallback URL.

- [ ] **Step 8: Run public/backend checks and verify GREEN**

Run: `cd backend && go test ./internal/transport/http/publicapi ./internal/bootstrap ./internal/transport/http/adminapi -count=1 && go test ./tests/contract ./tests/generatedcontract -count=1`

Expected: PASS.

- [ ] **Step 9: Commit the delivery mapping slice**

```bash
git add .env.example backend/internal/transport/http/publicapi backend/internal/bootstrap backend/internal/transport/http/adminapi
git commit -m "feat(api): deliver localized public POIs" -m "Task-ID: web-poi/01-build-web-poi-first-slice"
```

### Task 4: Establish the 13-Locale Web Shell

**Files:**
- Modify: `apps/web/package.json`
- Modify: `pnpm-lock.yaml`
- Modify: `apps/web/next.config.ts`
- Create: `apps/web/lib/i18n/locales.ts`
- Create: `apps/web/lib/i18n/locales.test.ts`
- Create: `apps/web/lib/i18n/routing.ts`
- Create: `apps/web/lib/i18n/request.ts`
- Create: `apps/web/messages/{en,zh-CN,zh-TW,ja,ko,vi,th,ms,fr,it,id,ru,pt}.json`
- Create: `apps/web/proxy.ts`
- Create: `apps/web/app/[locale]/layout.tsx`
- Create: `apps/web/features/web-shell/web-shell.tsx`
- Create: `apps/web/features/web-shell/web-shell.test.tsx`
- Create: `apps/web/public/icons/logo.svg`
- Create: `apps/web/public/icons/logo-white.svg`
- Delete: `apps/web/app/layout.tsx`
- Delete: `apps/web/app/page.tsx`
- Delete: `apps/web/app/[locale]/cities/page.tsx`
- Delete: `apps/web/features/city/cities.fixture.ts`
- Delete: `apps/web/features/city/city-list.tsx`
- Delete: `apps/web/features/city/city-list.test.tsx`
- Delete: `apps/web/tests/city-visual.spec.ts`
- Delete: `apps/web/tests/city-visual.spec.ts-snapshots/web-cities-default.png`

**Interfaces:**
- Consumes: Next.js 16 async params, `proxy.ts`, and next-intl 4 request configuration.
- Produces: `WebLocale`, `PublicLocale`, `isWebLocale`, `toPublicLocale`, locale-aware navigation, and a production shell without runtime fixtures.

- [ ] **Step 1: Add exact dependencies**

Run: `pnpm --filter @travel-china/web add @travel-china/api-client@workspace:* next-intl@4.13.6`

Expected: `apps/web/package.json` and `pnpm-lock.yaml` record the workspace client and exact next-intl version.

- [ ] **Step 2: Write failing locale tests**

```ts
expect(webLocales).toEqual([
  "en", "zh-CN", "zh-TW", "ja", "ko", "vi", "th",
  "ms", "fr", "it", "id", "ru", "pt",
]);
expect(toPublicLocale("zh-CN")).toBe("zh");
for (const locale of webLocales.filter((value) => value !== "zh-CN")) {
  expect(toPublicLocale(locale)).toBe(locale);
}
expect(isWebLocale("zh")).toBe(false);
```

Add a catalog completeness test that loads every JSON catalog, compares its flattened key set with `en.json`, rejects values equal to their message key, and requires non-empty localized category/state labels.

- [ ] **Step 3: Run locale tests and verify RED**

Run: `pnpm --filter @travel-china/web test -- locales.test.ts`

Expected: FAIL because locale utilities/catalogs do not exist.

- [ ] **Step 4: Implement locale and next-intl configuration**

`locales.ts` must export exact literal tuples/types and a total switch for `toPublicLocale`. `routing.ts` must call `defineRouting({locales: webLocales, defaultLocale: "en", localePrefix: "always"})` and export `Link`, `redirect`, `usePathname`, and `useRouter` from `createNavigation(routing)`.

`request.ts` must await `requestLocale`, call `notFound()` for unsupported values, and import exactly one locale JSON file. Wrap `next.config.ts` with `createNextIntlPlugin("./lib/i18n/request.ts")` and transpile both `@travel-china/ui` and `@travel-china/api-client`.

Each catalog must contain the same namespaced keys: `Shell.brand`, `Shell.pois`, `Shell.language`; `Poi.category.{all,attraction,restaurant,museum,shopping,experience,embassy}`; `Poi.list.{eyebrow,title,intro,loading,emptyTitle,emptyBody,errorTitle,errorBody,retry,clearFilters,details,referencePrice,noImage,nextPage}`; `Poi.detail.{back,overview,gallery,address,hours,facilities,referencePrice,updatedAt,categoryDetails,externalWarning,notFoundTitle,notFoundBody}`. All 13 catalogs use the target language; brand remains `Travel China` in every catalog.

- [ ] **Step 5: Implement locale routing and shell**

Use `createMiddleware(routing)` in `apps/web/proxy.ts` with a matcher that excludes `/api`, `/_next`, and files containing a dot. The locale layout must:

```tsx
export function generateStaticParams() {
  return webLocales.map((locale) => ({locale}));
}

export default async function LocaleLayout({children, params}: Props) {
  const {locale} = await params;
  if (!isWebLocale(locale)) notFound();
  setRequestLocale(locale);
  return (
    <html lang={locale}>
      <body>
        <NextIntlClientProvider>
          <WebShell locale={locale}>{children}</WebShell>
        </NextIntlClientProvider>
      </body>
    </html>
  );
}
```

The shell renders only brand, POI navigation, and a labeled locale selector/list. Preserve the current path when switching locale. Reproduce the in-scope visual treatment from the approved prototype `Header.tsx`: 64px white sticky header on POI routes, centered `max-w-7xl` content, logo at the left, medium-weight navigation, China-red active/hover state, subtle shadow, and a compact responsive menu at the same `md` breakpoint. Copy the prototype logo assets into `apps/web/public/icons/` and use them directly. Do not render search, currency, login, favorites, customer service, or consultation placeholders.

- [ ] **Step 6: Remove the production city fixture route**

Delete the listed city route, feature fixture, component test, visual test, and snapshot. Keep unrelated static assets only if another tracked reference still uses them; otherwise remove the unused city JPEGs in the same commit and mention their recoverability in the implementation handoff.

- [ ] **Step 7: Run Web shell checks and verify GREEN**

Run: `pnpm --filter @travel-china/web test && pnpm --filter @travel-china/web typecheck && pnpm --filter @travel-china/web lint`

Expected: PASS with 13 catalogs, locale mapping, unsupported-locale rejection, shell accessibility, and no city fixture route imports.

- [ ] **Step 8: Commit the locale shell slice**

```bash
git add apps/web pnpm-lock.yaml
git commit -m "feat(web): establish localized public shell" -m "Task-ID: web-poi/01-build-web-poi-first-slice"
```

### Task 5: Build the Deep POI Module and Its Two Adapters

**Files:**
- Create: `apps/web/features/poi/model.ts`
- Create: `apps/web/features/poi/slug.ts`
- Create: `apps/web/features/poi/slug.test.ts`
- Create: `apps/web/features/poi/query.ts`
- Create: `apps/web/features/poi/query.test.ts`
- Create: `apps/web/features/poi/http-adapter.ts`
- Create: `apps/web/features/poi/http-adapter.test.ts`
- Create: `apps/web/features/poi/server.ts`
- Create: `apps/web/features/poi/testing/in-memory-adapter.ts`
- Create: `apps/web/features/poi/testing/in-memory-adapter.test.ts`

**Interfaces:**
- Consumes: generated `listPois`, `getPoi`, generated public DTOs, `serverRequestOptions`, `ApiError`, and `toPublicLocale`.
- Produces: one `PoiReader` Interface with production HTTP and in-memory test Adapters.

- [ ] **Step 1: Write failing slug and query tests**

Cover Unicode NFKC normalization, punctuation collapse, an all-symbol name becoming `poi`, a trailing 36-character UUID, malformed route segments, and canonical generation:

```ts
expect(slugifyPoiName("  深圳・湾  ")).toBe("深圳-湾");
expect(slugifyPoiName("***")).toBe("poi");
expect(parsePoiRouteSegment(`old-name-${id}`)).toEqual({id, slug: "old-name"});
expect(canonicalPoiHref("zh-CN", id, "深圳湾公园")).toBe(
  `/zh-CN/pois/深圳湾公园-${id}`,
);
```

Query tests must reject invalid UUIDs, category, cursor arrays, partial geo triples, out-of-range coordinates/radius, and limit outside 1–100. They must serialize category/city/cuisine/facility/geo/cursor deterministically and preserve filters in `nextPageHref`.

- [ ] **Step 2: Run slug/query tests and verify RED**

Run: `pnpm --filter @travel-china/web test -- slug.test.ts query.test.ts`

Expected: FAIL because the Module does not exist.

- [ ] **Step 3: Define the small Module Interface**

Use these exact public types in `model.ts`:

```ts
export type PoiCategory = "attraction" | "restaurant" | "museum" | "shopping" | "experience" | "embassy";

export interface PoiListQuery {
  limit: number;
  cursor?: string;
  cityId?: string;
  category?: PoiCategory;
  cuisineId?: string;
  facilityId?: string;
  latitude?: number;
  longitude?: number;
  radiusMeters?: number;
}

export type PoiListOutcome =
  | {kind: "ready"; page: PoiListPage}
  | {kind: "invalid-query"; field: string}
  | {kind: "unavailable"; retryable: boolean};

export type PoiDetailOutcome =
  | {kind: "ready"; page: PoiDetailPage}
  | {kind: "not-found"}
  | {kind: "redirect"; canonicalHref: string}
  | {kind: "unavailable"; retryable: boolean};

export interface PoiReader {
  list(query: PoiListQuery, locale: WebLocale): Promise<PoiListOutcome>;
  detail(routeSegment: string, locale: WebLocale): Promise<PoiDetailOutcome>;
}
```

Define `PoiListItem`, `PoiListPage`, `PoiDetailPage`, `PoiMedia`, `NamedReference`, and the six discriminated page-model category details in this file. Preserve HTTP dates as ISO strings and money as `{amount: string; currency: "CNY"}` so models cross Server Component props without class instances or floating-point conversion. The category union is exact:

```ts
export type PoiCategoryDetails =
  | {category: "attraction"; type: NamedReference; recommendedDurationMinutes?: number}
  | {category: "restaurant"; cuisine: NamedReference; isHalal?: boolean; isVegetarian?: boolean; priceRange?: number}
  | {category: "museum"; type: NamedReference; isFree: boolean}
  | {category: "shopping"; shoppingType: NamedReference; representativeBrands: readonly string[]; hasDiningArea?: boolean; hasParking?: boolean}
  | {category: "experience"; experienceCategory: NamedReference; durationMinutes?: number}
  | {category: "embassy"; countryCode: string; missionType: "embassy" | "consulate" | "consulate_general"; phone?: string; emergencyPhone?: string; website?: string; email?: string; consularHours?: string; visaService: boolean; visaAppointmentUrl?: string};
```

No page-model file imports generated DTO types.

- [ ] **Step 4: Implement slug/query utilities and verify GREEN**

Run: `pnpm --filter @travel-china/web test -- slug.test.ts query.test.ts`

Expected: PASS.

- [ ] **Step 5: Write failing production Adapter tests**

Inject a recording `fetch` into `createHttpPoiReader({baseURL, fetch})`. Assert list/detail invoke generated paths with Public locale `zh`, map every DTO field into page models, convert `ApiError` 404 to `not-found`, 400 to `invalid-query`, 5xx/network failures to `unavailable`, and stale slugs to `redirect`. Assert fetch receives:

```ts
expect(init.next).toEqual({revalidate: 300});
expect(new Headers(init.headers).get("Accept-Language")).toBe("zh");
```

Also assert the source file imports operations from `@travel-china/api-client` and contains no manually constructed `/api/v1/pois` path literal.

- [ ] **Step 6: Run HTTP Adapter tests and verify RED**

Run: `pnpm --filter @travel-china/web test -- http-adapter.test.ts`

Expected: FAIL because the Adapter does not exist.

- [ ] **Step 7: Implement production and in-memory Adapters**

Export:

```ts
export const PUBLIC_CONTENT_REVALIDATE_SECONDS = 300;
export function createHttpPoiReader(options: {
  baseURL: string;
  fetch?: typeof globalThis.fetch;
}): PoiReader;
export function createInMemoryPoiReader(records: readonly PoiDetailPage[]): PoiReader;
```

The HTTP Adapter calls only generated `listPois/getPoi`, passing `serverRequestOptions` with a fetch wrapper that adds `next: {revalidate: 300}`. Validate `PUBLIC_API_BASE_URL` in `server.ts`, create one production reader, and memoize detail reads with React `cache` so Metadata and page rendering share the request. The in-memory Adapter imports only page-model/query/slug utilities and is referenced only by tests.

- [ ] **Step 8: Run Module and boundary checks and verify GREEN**

Run: `pnpm --filter @travel-china/web test && pnpm --filter @travel-china/web typecheck && pnpm check:boundaries`

Expected: PASS; generated DTOs appear only in `http-adapter.ts` and tests, and runtime files do not import the testing Adapter.

- [ ] **Step 9: Commit the Module slice**

```bash
git add apps/web/features/poi
git commit -m "feat(web): add deep POI read module" -m "Task-ID: web-poi/01-build-web-poi-first-slice"
```

### Task 6: Deliver the POI List Route and Complete States

**Files:**
- Create: `apps/web/features/poi/poi-list.tsx`
- Create: `apps/web/features/poi/poi-list.test.tsx`
- Create: `apps/web/app/[locale]/pois/page.tsx`
- Create: `apps/web/app/[locale]/pois/loading.tsx`
- Create: `apps/web/app/[locale]/pois/error.tsx`
- Modify: `apps/web/app/globals.css`

**Interfaces:**
- Consumes: `PoiReader.list`, `parsePoiListQuery`, page models, next-intl catalogs, and locale-aware `Link`.
- Produces: server-rendered list at `/{locale}/pois` with category/filter/cursor URL state.

- [ ] **Step 1: Write failing list component tests**

Render explicit outcomes and assert:

- ready cards show category, localized name, city, summary, public cover or branded no-image state, reference-price wording, and canonical detail links;
- only the six-category selector is visible because no reliable city/dictionary selection source exists yet;
- the next-page link preserves category/city/cuisine/facility/geo parameters and replaces cursor;
- loading exposes `role=status` and `aria-busy=true`;
- empty retains a clear-filter link;
- invalid query names the field without echoing unsafe input;
- unavailable exposes `role=alert` and a GET retry preserving the URL.
- the page preserves the approved prototype's recognizable visual language: China-red-to-red-700 introduction banner, `max-w-7xl` container, responsive one/two/three-column grid, rounded-2xl image cards, dark bottom image gradient, white overlaid title, red category pills, restrained shadow, image zoom and card lift on hover, and equivalent visible keyboard focus.

- [ ] **Step 2: Run list tests and verify RED**

Run: `pnpm --filter @travel-china/web test -- poi-list.test.tsx`

Expected: FAIL because the list renderer does not exist.

- [ ] **Step 3: Implement the list renderer**

Use semantic `main/section/article`, a real GET form for category, localized labels, server-safe links, `loading="eager"` plus `fetchPriority="high"` for the deterministic first cover, and lazy loading thereafter. Render API-provided media URLs as controlled `<img>` elements with explicit width/height or aspect ratio; never derive URLs from IDs. Reimplement the list visuals from the prototype rather than importing prototype React components or Tailwind configuration.

- [ ] **Step 4: Compose the App Router list page**

The async page awaits `params` and `searchParams`, validates the locale, calls `parsePoiListQuery`, then calls the production reader. Keep `export const revalidate = 300` as a statically analyzable route value in addition to the fetch-level setting. `loading.tsx` renders the same list loading state. `error.tsx` is a Client Component whose retry button calls `reset()` and whose copy comes from the current locale catalog.

- [ ] **Step 5: Run list route checks and verify GREEN**

Run: `pnpm --filter @travel-china/web test -- poi-list.test.tsx && pnpm --filter @travel-china/web typecheck && pnpm --filter @travel-china/web lint`

Expected: PASS.

- [ ] **Step 6: Commit the list slice**

```bash
git add apps/web/features/poi/poi-list.tsx apps/web/features/poi/poi-list.test.tsx 'apps/web/app/[locale]/pois' apps/web/app/globals.css
git commit -m "feat(web): render published POI list" -m "Task-ID: web-poi/01-build-web-poi-first-slice"
```

### Task 7: Deliver Canonical POI Detail and SEO Metadata

**Files:**
- Create: `apps/web/features/poi/poi-detail.tsx`
- Create: `apps/web/features/poi/poi-detail.test.tsx`
- Create: `apps/web/app/[locale]/pois/[poi]/page.tsx`
- Create: `apps/web/app/[locale]/pois/[poi]/not-found.tsx`
- Create: `apps/web/app/[locale]/pois/[poi]/loading.tsx`
- Create: `apps/web/app/[locale]/pois/[poi]/error.tsx`

**Interfaces:**
- Consumes: memoized `PoiReader.detail` outcome and canonical URL helpers.
- Produces: detail content, six conditional category sections, 404, permanent canonical redirect, and localized Metadata/Open Graph.

- [ ] **Step 1: Write failing detail renderer tests**

Use one fixture per category and assert the shared title/city/category/gallery/description/address/price/opening/facility sections, then exact applicable fields for each category. Assert missing optional blocks disappear, embassy rating is absent, external website/appointment links use `target="_blank" rel="noreferrer"` and include the localized departure warning, and no favorite/consultation/map/share/purchase controls appear.

Also assert the approved prototype composition: gray page canvas, centered `max-w-7xl` content, 360px responsive mosaic gallery with a dominant left image and up to four thumbnails, bottom title/category/rating overlay, rounded-xl white panels, two-column information tiles, and desktop `2:1` content/sidebar layout collapsing to one column. Controls omitted by scope must not leave visual gaps or empty cards.

- [ ] **Step 2: Run detail tests and verify RED**

Run: `pnpm --filter @travel-china/web test -- poi-detail.test.tsx`

Expected: FAIL because the detail renderer does not exist.

- [ ] **Step 3: Implement the detail renderer and states**

Render semantic heading order, breadcrumb back to `/{locale}/pois`, a responsive gallery with alt text, conditional content sections, local date/number formatting through next-intl, and explicit “reference” wording for prices. Use the discriminated `categoryDetails.category` switch with an exhaustive `never` check. Recreate the approved prototype `POIDetail.tsx` hierarchy and responsive styling, but source every field from the page model and keep excluded interactive features absent.

- [ ] **Step 4: Write route/Metadata tests around outcome helpers**

Extract a pure helper that maps `PoiDetailOutcome` to route action data. Assert malformed UUID/not-found chooses 404, stale slug chooses canonical redirect, unavailable chooses error rendering, and ready Metadata contains localized title/description, canonical URL, all 13 `alternates.languages` URLs, and an Open Graph image only when public media exists.

- [ ] **Step 5: Compose detail route and Metadata**

Both `generateMetadata` and the page call the same React-cached `readPoiDetail(routeSegment, locale)`. The page calls `notFound()` for malformed/missing/offline results and `permanentRedirect(canonicalHref)` for a stale slug. Metadata never exposes query variants, raw IDs as titles, or storage keys. Keep `export const revalidate = 300` literal.

- [ ] **Step 6: Run detail/Web checks and verify GREEN**

Run: `pnpm --filter @travel-china/web test && pnpm --filter @travel-china/web typecheck && pnpm --filter @travel-china/web lint && pnpm --filter @travel-china/web build`

Expected: PASS with list/detail build output and no production fixture import.

- [ ] **Step 7: Commit the detail slice**

```bash
git add apps/web/features/poi/poi-detail.tsx apps/web/features/poi/poi-detail.test.tsx 'apps/web/app/[locale]/pois/[poi]'
git commit -m "feat(web): render canonical POI details" -m "Task-ID: web-poi/01-build-web-poi-first-slice"
```

### Task 8: Add Deterministic Visual and Real-Go Smoke Fixtures

**Files:**
- Create: `backend/cmd/web-poi-test-fixture/main.go`
- Create: `backend/cmd/web-poi-test-fixture/main_test.go`
- Create: `apps/web/tests/poi-visual.spec.ts`
- Create: `apps/web/tests/poi-smoke.spec.ts`
- Create after approved visual run: `apps/web/tests/poi-visual.spec.ts-snapshots/web-pois-list.png`
- Create after approved visual run: `apps/web/tests/poi-visual.spec.ts-snapshots/web-pois-detail.png`
- Modify: `playwright.config.ts`

**Interfaces:**
- Consumes: real migrations, `postgres.NewPOIService`, `bootstrap.BuildAPI`, the production Web HTTP Adapter, and browser routes.
- Produces: a test-only process on ports `18080` (API), `18081` (internal health), and `18082` (media/control), plus deterministic Playwright evidence.

- [ ] **Step 1: Write failing fixture-process tests**

Test the pure fixture builder creates exactly six valid draft commands, each has 13 required localized fields/media alt texts, uses only the matching category projection/reference, and publishes with stable IDs/order. Test media handler paths reject traversal and serve `image/svg+xml` only for the known synthetic key.

- [ ] **Step 2: Run fixture tests and verify RED**

Run: `cd backend && go test ./cmd/web-poi-test-fixture -count=1`

Expected: FAIL because the fixture command does not exist.

- [ ] **Step 3: Implement the test fixture process**

The command must:

1. start `postgis/postgis:16-3.4` through the existing Testcontainers dependency;
2. apply all Goose migrations and the development seed;
3. create and publish one deterministic POI in each of the six categories through `postgres.NewPOIService`;
4. start the real `bootstrap.BuildAPI` with `PUBLIC_MEDIA_BASE_URL=http://127.0.0.1:18082/media/`;
5. serve the known synthetic SVG under `/media/dev/synthetic/shenzhen-placeholder.svg`;
6. expose test-only `/__test/reset` and `/__test/offline/{id}` controls on port 18082, never on the production API router;
7. terminate HTTP servers and the container on SIGINT/SIGTERM.

Keep fixture creation in this command; do not add it to `cmd/api`, production bootstrap, or Web runtime.

- [ ] **Step 4: Configure Playwright servers**

Add the Go fixture as the first `webServer`, wait for `http://127.0.0.1:18081/healthz`, and start Web with `PUBLIC_API_BASE_URL=http://127.0.0.1:18080`. Preserve the Admin server for existing Admin visual suites. Set `fullyParallel: false` for the POI smoke group or mark its describe block serial so the offline mutation cannot race snapshots.

- [ ] **Step 5: Add visual tests and capture baselines**

Before capturing baselines, inspect the approved prototype at `1440x900` and `1024px` using `/cities`, `/poi/attraction/a1`, `Header.tsx`, `Cities.tsx`, `PoiCard.tsx`, and `POIDetail.tsx` as the visual oracle. At `1440x900`, reset the fixture, open `/zh-CN/pois`, disable animation, and capture `web-pois-list.png`; open the first canonical detail and capture `web-pois-detail.png`. At width `1024`, assert navigation, category selector, next/detail links, gallery, and back link remain visible/operable with no horizontal document overflow. The visual review must explicitly compare palette, header height/container, banner, grid/card geometry, gallery geometry, panel radius/shadow, typography hierarchy, hover/focus states, and responsive collapse; content and omitted out-of-scope controls may differ.

Run: `pnpm --filter @travel-china/testing exec playwright test web/tests/poi-visual.spec.ts --config=../../playwright.config.ts --update-snapshots`

Expected: two deterministic approved PNG baselines and passing 1024px checks.

- [ ] **Step 6: Add the real-Go browser smoke**

The smoke must reset, browse the Web list, open a detail, request a stale slug and assert the final canonical URL, then call the test-only offline control. Assert both direct Public API list and detail exclude the offlined ID immediately; the Web cache is allowed its documented 300-second window and is separately proven to use that value in Task 5.

Run: `pnpm --filter @travel-china/testing exec playwright test web/tests/poi-smoke.spec.ts --config=../../playwright.config.ts`

Expected: PASS through the real Go handler and ephemeral PostgreSQL publication records.

- [ ] **Step 7: Commit visual and smoke coverage**

```bash
git add backend/cmd/web-poi-test-fixture apps/web/tests playwright.config.ts
git commit -m "test(web): cover POI visuals and public smoke" -m "Task-ID: web-poi/01-build-web-poi-first-slice"
```

### Task 9: Run Central Gates, Review the Whole Slice, and Close the Trace

**Files:**
- Modify lifecycle only: `.trace/web-poi/01-build-web-poi-first-slice/task.json`
- Create: `.trace/web-poi/01-build-web-poi-first-slice/result.json`
- Modify: `.scratch/web-poi/issues/01-build-web-poi-first-slice.md`
- Modify: `.scratch/web-poi/map.md`

**Interfaces:**
- Consumes: every committed implementation and every mapped acceptance command.
- Produces: validated implementation commits plus a separate immutable trace-close commit.

- [ ] **Step 1: Run focused gates from a clean implementation worktree**

```bash
make api-check
make sqlc-compile
cd backend && go test ./internal/content/postgres ./internal/transport/http/publicapi ./internal/bootstrap ./tests/contract ./tests/generatedcontract ./tests/integration -count=1
cd ..
pnpm --filter @travel-china/api-client typecheck
pnpm --filter @travel-china/web test
pnpm --filter @travel-china/web typecheck
pnpm --filter @travel-china/web lint
pnpm --filter @travel-china/web build
pnpm --filter @travel-china/testing exec playwright test web/tests/poi-visual.spec.ts web/tests/poi-smoke.spec.ts --config=../../playwright.config.ts
```

Expected: every command exits 0.

- [ ] **Step 2: Run the repository-wide quality gate**

```bash
make backend-check
make api-check
make db-test
pnpm format:check
pnpm check:boundaries
pnpm lint
pnpm typecheck
pnpm test
pnpm build
pnpm test:visual
git diff --check
```

Expected: every command exits 0 and generated outputs remain clean.

- [ ] **Step 3: Review Standards and Spec coverage**

Review `execution.baseCommit..HEAD` against repository instructions and the approved design. Explicitly verify: database/OpenAPI/Web field mappings; no production fixture fallback; no storage key leak; six-category exhaustiveness; 13 locale catalogs and `zh-CN→zh`; 300-second cache semantics; canonical/404/Metadata behavior; semantic HTML, keyboard access, and 1024px operability; and faithful in-scope visual parity with `/Users/zhengwei/Downloads/旅迹中国` at 1440px and 1024px. Correct findings within the approved scope and rerun affected checks.

- [ ] **Step 4: Commit any review corrections**

```bash
git add -u
git commit -m "fix(web): address POI slice review" -m "Task-ID: web-poi/01-build-web-poi-first-slice"
```

Skip this commit when review produces no changes.

- [ ] **Step 5: Build and validate the durable result**

Read `result.schema.json`, record actual command/exit evidence for every acceptance criterion, enumerate every non-scratch/non-trace file changed in `baseCommit..implementationHead`, and populate a compact `contextCapsule`. Set the ticket/map to `resolved`, every task step to `completed`, task status to `closed`, and `closedAt` only after all required checks pass.

Run:

```bash
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py \
  .trace/web-poi/01-build-web-poi-first-slice --repo-root . --check-git
```

Expected: validation exits 0 and every implementation commit in the recorded range has the exact Task-ID trailer.

- [ ] **Step 6: Make the separate trace-close commit**

```bash
git add .trace/web-poi/01-build-web-poi-first-slice .scratch/web-poi
git commit -m "chore(trace): close web-poi/01-build-web-poi-first-slice"
```

The trace-close commit is not included in `result.json.changes.commits`.
