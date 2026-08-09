# Database migrations and development seeds

`db/migrations` is the ordered production schema history. Migrations use Goose annotations and must remain reversible in disposable databases. Production automation exposes only `up`, `status`, and `version`; a deployed database is repaired forward instead of running automatic down migrations.

`db/seeds/dev` is opt-in development/test data. It is not part of production migration history. The seed contains only a Shenzhen support record, one rights-cleared synthetic media asset, and clearly synthetic dictionary fixtures with all 13 supported locales. It contains no scraped POI or invented production translation.

## Relationship integrity without database constraints

Business migrations never delegate relationship integrity or deletion to PostgreSQL. Stable UUID relation columns remain strongly typed, required where appropriate, and indexed for both reads and reverse-dependency scans. The owning Go Module must implement every relationship through this protocol:

1. Lock and validate the target in the same transaction before writing the relation: it must exist, not be soft-deleted, and have the required kind/status.
2. Before a soft delete or retention-driven hard delete, scan every registered reverse relation and reject the delete while dependants exist.
3. Remove or replace owned child rows explicitly in an auditable transaction; no implicit child deletion is available.
4. Run periodic Worker reconciliation for orphaned city, dictionary, media, POI, publication, import, actor, Outbox, and Job identities. Reconciliation reports stable counts/sample IDs and never guesses a repair.
5. Revalidate the full POI aggregate at publication so an invalid draft relationship never enters an immutable public snapshot.

The initial relationship registry is:

| Relation family | Write validation | Deletion protection | Reconciliation path |
|---|---|---|---|
| `pois.city_id` | Content locks an active city | City deletion scans POIs | City-to-POI orphan query |
| POI dictionary IDs and facility links | Content locks the typed, active dictionary row and checks POI-category applicability | Dictionary deactivation/hard delete scans each typed column/link | One query per closed dictionary kind |
| `poi_media.media_asset_id` | Content locks a ready, rights-cleared media asset | Media deletion scans POI media links | Media-link orphan query |
| POI child and publication IDs | Content locks the owning POI; publication pointer is changed in the publication transaction | POI/publication cleanup scans all child/pointer relations | POI-child and current-publication orphan queries |
| Import batch/record/POI/Job IDs | Importing locks the owning batch/record and uses the POI Interface for formal data | Retention scans matches, suggestions, replays, and jobs | Import graph orphan queries |
| Actor/object/event identities | Owning application records stable identity plus audit snapshot fields | Identity erasure follows audited retention policy | Actor/object/event reconciliation queries |

Run the development seed after migrations with a PostgreSQL client:

```bash
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f db/seeds/dev/00001_shenzhen_and_media.sql
```
