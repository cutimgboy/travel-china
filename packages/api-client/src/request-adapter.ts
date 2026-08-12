import { toApiError } from "./errors.ts";

export interface ApiRequestContext {
  baseURL: string;
  credentials?: RequestCredentials;
  headers?: HeadersInit;
  fetch?: typeof globalThis.fetch;
}

export interface ApiRequestOptions extends RequestInit {
  apiRequestContext?: ApiRequestContext;
}

export async function apiRequest<T>(
  path: string,
  options?: ApiRequestOptions,
): Promise<T> {
  if (!options?.apiRequestContext) {
    throw new Error(
      "Generated API operations require browserRequestOptions or serverRequestOptions.",
    );
  }

  const {
    apiRequestContext,
    headers: requestHeaders,
    ...requestInit
  } = options;
  const headers = new Headers(apiRequestContext.headers);
  new Headers(requestHeaders).forEach((value, name) =>
    headers.set(name, value),
  );
  const fetch = apiRequestContext.fetch ?? globalThis.fetch;
  const response = await fetch(joinURL(apiRequestContext.baseURL, path), {
    ...requestInit,
    headers,
    ...((requestInit.credentials ?? apiRequestContext.credentials) === undefined
      ? {}
      : {
          credentials: requestInit.credentials ?? apiRequestContext.credentials,
        }),
  });

  if (!response.ok) {
    throw await toApiError(response);
  }

  const body = [204, 205, 304].includes(response.status)
    ? undefined
    : await response.text();
  const data = body === undefined || body === "" ? undefined : JSON.parse(body);
  return { data, status: response.status, headers: response.headers } as T;
}

function joinURL(baseURL: string, path: string): string {
  if (/^https?:\/\//.test(path)) {
    return path;
  }
  if (baseURL === "") {
    return path;
  }
  return `${baseURL.replace(/\/$/, "")}/${path.replace(/^\//, "")}`;
}
