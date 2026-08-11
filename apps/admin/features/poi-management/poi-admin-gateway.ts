import type {
  PoiListCapabilities,
  PoiListPage,
  PoiListQuery,
} from "./poi-admin-model";

/**
 * The feature-level list use case. A generated-client implementation is
 * intentionally deferred until the Admin API contract is available.
 */
export interface PoiAdminGateway {
  readonly listCapabilities: PoiListCapabilities;
  list(query: PoiListQuery): Promise<PoiListPage>;
}
