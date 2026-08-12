import type {
  PoiEditorOption,
  PoiListCapabilities,
  PoiListPage,
  PoiListQuery,
  PoiStatusLogEntry,
  PoiStatusView,
} from "./poi-admin-model";
import type { PoiEditorDraft } from "./poi-editor-draft";

export interface SavePoiDraftCommand {
  draft: PoiEditorDraft;
  idempotencyKey: string;
  poiId: string;
  version: number;
}

export interface VersionedPoiAction {
  idempotencyKey: string;
  poiId: string;
  version: number;
}

export interface PoiEditorRecord {
  draft: PoiEditorDraft;
  id: string;
  status: PoiStatusView;
  version: number;
}

export interface PoiEditorOptions {
  cities: readonly PoiEditorOption[];
  experienceCategories?: readonly PoiEditorOption[];
  facilities: readonly PoiEditorOption[];
  mediaAssets?: readonly PoiEditorOption[];
  museumTypes?: readonly PoiEditorOption[];
  poiTypes?: readonly PoiEditorOption[];
  restaurantCuisines?: readonly PoiEditorOption[];
  shoppingTypes?: readonly PoiEditorOption[];
}

export interface PoiFieldError {
  code: string;
  field: string;
  messageKey?: string;
}

export type PoiAdminFailure =
  | { kind: "unauthorized"; requestId: string }
  | { kind: "forbidden"; requestId: string }
  | { kind: "notFound"; requestId: string }
  | { kind: "conflict"; requestId: string }
  | {
      fieldErrors: readonly PoiFieldError[];
      kind: "validation";
      requestId: string;
    }
  | { kind: "service"; requestId: string; retryable: boolean };

export function isPoiAdminFailure(value: unknown): value is PoiAdminFailure {
  if (typeof value !== "object" || value === null) return false;
  const candidate = value as {
    fieldErrors?: unknown;
    kind?: unknown;
    requestId?: unknown;
    retryable?: unknown;
  };
  if (typeof candidate.requestId !== "string") return false;
  if (
    candidate.kind === "unauthorized" ||
    candidate.kind === "forbidden" ||
    candidate.kind === "notFound" ||
    candidate.kind === "conflict"
  ) {
    return true;
  }
  if (candidate.kind === "validation") {
    return Array.isArray(candidate.fieldErrors);
  }
  return (
    candidate.kind === "service" && typeof candidate.retryable === "boolean"
  );
}

/**
 * The feature-level list use case. A generated-client implementation is
 * intentionally deferred until the Admin API contract is available.
 */
export interface PoiAdminGateway {
  readonly listCapabilities: PoiListCapabilities;
  createDraft(
    draft: PoiEditorDraft,
    idempotencyKey: string,
  ): Promise<PoiEditorRecord>;
  list(query: PoiListQuery): Promise<PoiListPage>;
  loadEditor(poiId: string): Promise<PoiEditorRecord>;
  loadEditorOptions(): Promise<PoiEditorOptions>;
  loadStatusLog(poiId: string): Promise<readonly PoiStatusLogEntry[]>;
  offline(command: VersionedPoiAction): Promise<PoiEditorRecord>;
  publish(command: VersionedPoiAction): Promise<PoiEditorRecord>;
  saveDraft(command: SavePoiDraftCommand): Promise<PoiEditorRecord>;
  softDelete(command: VersionedPoiAction): Promise<void>;
}
