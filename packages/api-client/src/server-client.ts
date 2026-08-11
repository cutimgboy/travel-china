import type { ApiRequestOptions } from "./request-adapter.ts";

export interface ServerClientOptions {
  baseURL: string;
  cookie?: string;
  locale?: string;
  requestId?: string;
  traceparent?: string;
  fetch?: typeof globalThis.fetch;
}

export function serverRequestInit(
  options: ServerClientOptions,
  init: RequestInit = {},
): RequestInit {
  const headers = new Headers(init.headers);
  if (options.cookie) {
    headers.set("Cookie", options.cookie);
  }
  if (options.locale) {
    headers.set("Accept-Language", options.locale);
  }
  if (options.requestId) {
    headers.set("X-Request-ID", options.requestId);
  }
  if (options.traceparent) {
    headers.set("traceparent", options.traceparent);
  }

  return {
    ...init,
    headers,
  };
}

export function createServerFetch(options: ServerClientOptions): typeof fetch {
  return (input, init) => {
    const requestURL = requestURLFrom(input);
    return fetch(
      joinURL(options.baseURL, requestURL),
      serverRequestInit(options, init),
    );
  };
}

export function serverRequestOptions(
  options: ServerClientOptions,
  init: RequestInit = {},
): ApiRequestOptions {
  if (options.baseURL === "") {
    throw new Error("serverRequestOptions requires a non-empty baseURL.");
  }
  return {
    ...init,
    apiRequestContext: {
      baseURL: options.baseURL,
      headers: requestHeaders(options),
      ...(options.fetch === undefined ? {} : { fetch: options.fetch }),
    },
  };
}

function requestURLFrom(input: RequestInfo | URL): string {
  if (typeof input === "string" || input instanceof URL) {
    return input.toString();
  }
  return input.url;
}

function joinURL(baseURL: string, requestURL: string): string {
  if (/^https?:\/\//.test(requestURL)) {
    return requestURL;
  }
  return `${baseURL.replace(/\/$/, "")}/${requestURL.replace(/^\//, "")}`;
}

function requestHeaders(options: ServerClientOptions): Headers {
  const headers = new Headers();
  if (options.cookie) {
    headers.set("Cookie", options.cookie);
  }
  if (options.locale) {
    headers.set("Accept-Language", options.locale);
  }
  if (options.requestId) {
    headers.set("X-Request-ID", options.requestId);
  }
  if (options.traceparent) {
    headers.set("traceparent", options.traceparent);
  }
  return headers;
}
