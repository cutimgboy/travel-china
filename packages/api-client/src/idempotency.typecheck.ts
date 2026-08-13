import { createPoi } from "./generated/admin/index.js";
import type { CreatePoiRequest } from "./generated/admin/model/index.js";

declare const request: CreatePoiRequest;

// @ts-expect-error Generated write operations must require an idempotency header argument.
void createPoi(request);

void createPoi(request, {
  "Idempotency-Key": "create-poi-1",
  "X-CSRF-Token": "csrf-create-poi-1",
});
