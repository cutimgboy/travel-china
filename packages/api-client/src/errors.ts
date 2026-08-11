export interface ApiFieldError {
  field: string;
  code: string;
  messageKey?: string;
}

export interface ApiErrorPayload {
  requestId: string;
  code: string;
  messageKey: string;
  fieldErrors: ApiFieldError[];
  retryable: boolean;
  retryAfterSeconds?: number;
}

export class ApiError extends Error {
  readonly status: number;
  readonly payload: ApiErrorPayload;

  constructor(status: number, payload: ApiErrorPayload) {
    super(payload.messageKey);
    this.name = "ApiError";
    this.status = status;
    this.payload = payload;
  }
}

export async function toApiError(response: Response): Promise<ApiError> {
  const payload = await response.json().catch(() => undefined);
  return new ApiError(
    response.status,
    isApiErrorPayload(payload) ? payload : fallbackPayload(response),
  );
}

function isApiErrorPayload(value: unknown): value is ApiErrorPayload {
  if (typeof value !== "object" || value === null) {
    return false;
  }
  const candidate = value as Partial<ApiErrorPayload>;
  return (
    typeof candidate.requestId === "string" &&
    typeof candidate.code === "string" &&
    typeof candidate.messageKey === "string" &&
    Array.isArray(candidate.fieldErrors) &&
    typeof candidate.retryable === "boolean"
  );
}

function fallbackPayload(response: Response): ApiErrorPayload {
  return {
    requestId: response.headers.get("X-Request-ID") ?? "",
    code: "unexpected_http_error",
    messageKey: "errors.unexpectedHttpError",
    fieldErrors: [],
    retryable: response.status >= 500,
  };
}
