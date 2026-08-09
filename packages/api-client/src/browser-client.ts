export interface BrowserClientOptions {
  baseURL?: string;
  locale?: string;
  requestId?: string;
}

export function browserRequestInit(options: BrowserClientOptions = {}, init: RequestInit = {}): RequestInit {
  const headers = new Headers(init.headers);
  if (options.locale) {
    headers.set("Accept-Language", options.locale);
  }
  if (options.requestId) {
    headers.set("X-Request-ID", options.requestId);
  }

  return {
    ...init,
    credentials: init.credentials ?? "include",
    headers,
  };
}

export function createBrowserFetch(options: BrowserClientOptions = {}): typeof fetch {
  const baseURL = options.baseURL ?? "";

  return (input, init) => {
    const requestURL = requestURLFrom(input);
    return fetch(joinURL(baseURL, requestURL), browserRequestInit(options, init));
  };
}

function requestURLFrom(input: RequestInfo | URL): string {
  if (typeof input === "string" || input instanceof URL) {
    return input.toString();
  }
  return input.url;
}

function joinURL(baseURL: string, requestURL: string): string {
  if (baseURL === "" || /^https?:\/\//.test(requestURL)) {
    return requestURL;
  }
  return `${baseURL.replace(/\/$/, "")}/${requestURL.replace(/^\//, "")}`;
}
