const TRACE_CONTEXT_HEADERS = ["traceparent", "tracestate", "baggage"] as const;
const REQUEST_CONTEXT_HEADERS = ["x-request-id"] as const;
const CONTEXT_HEADERS = [
  ...TRACE_CONTEXT_HEADERS,
  ...REQUEST_CONTEXT_HEADERS,
] as const;

export type RequestContextHeaders = Partial<
  Record<(typeof CONTEXT_HEADERS)[number], string>
>;

export function requestContextFromHeaders(
  headers: Headers,
): RequestContextHeaders {
  const contextHeaders: RequestContextHeaders = {};

  for (const header of CONTEXT_HEADERS) {
    const value = headers.get(header);
    if (value) {
      contextHeaders[header] = value;
    }
  }

  return contextHeaders;
}

export function headersWithBrowserRequestContext(headers?: HeadersInit) {
  const nextHeaders = new Headers(headers);
  const requestContext = browserRequestContext();

  if (!requestContext) {
    return nextHeaders;
  }

  for (const header of CONTEXT_HEADERS) {
    const value = requestContext[header];
    if (typeof value === "string" && value && !nextHeaders.has(header)) {
      nextHeaders.set(header, value);
    }
  }

  return nextHeaders;
}

function browserRequestContext(): Record<string, unknown> {
  if (typeof document === "undefined") return {};
  try {
    const value: unknown = JSON.parse(
      document.documentElement.dataset.requestContext ?? "{}",
    );
    return value !== null && typeof value === "object"
      ? (value as Record<string, unknown>)
      : {};
  } catch {
    return {};
  }
}
