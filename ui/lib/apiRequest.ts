import { headersWithBrowserRequestContext } from "./trace-context";

function hasJSONBody(body: RequestInit["body"]) {
  const nonJSONTypes = [
    globalThis.FormData,
    globalThis.URLSearchParams,
    globalThis.Blob,
  ];
  return (
    body != null &&
    !nonJSONTypes.some(
      (type) => typeof type === "function" && body instanceof type,
    )
  );
}

function headersForRequest(input: RequestInfo | URL, init?: RequestInit) {
  const headers = new Headers(
    input instanceof Request ? input.headers : undefined,
  );
  new Headers(init?.headers).forEach((value, key) => headers.set(key, value));
  if (hasJSONBody(init?.body) && !headers.has("Content-Type"))
    headers.set("Content-Type", "application/json");
  return headersWithBrowserRequestContext(headers);
}

export function requestWithContext(
  input: RequestInfo | URL,
  init?: RequestInit,
) {
  return new Request(input, {
    ...init,
    headers: headersForRequest(input, init),
  });
}
