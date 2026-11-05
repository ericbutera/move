const REQUEST_FAILED_MESSAGE = "Request failed";

export type ApiErrorDetails = {
  message?: string;
  errors?: Record<string, string[]>;
};

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function errorResponse(error: unknown) {
  const response = isRecord(error) ? error.response : undefined;
  return isRecord(response) ? response : undefined;
}

function responseMessage(data: unknown) {
  if (!isRecord(data)) return undefined;
  for (const key of ["detail", "message", "title"]) {
    const value = data[key];
    if (typeof value === "string" && value) return value;
  }
}

function problemFieldErrors(errors: unknown[]) {
  const fields: Record<string, string[]> = {};
  for (const error of errors) {
    if (!isRecord(error) || typeof error.message !== "string") continue;
    const location =
      typeof error.location === "string" ? error.location : "request";
    const field = location.replace(/^(body|query|path|header)\./, "");
    fields[field] ??= [];
    fields[field].push(error.message);
  }
  return fields;
}

function fieldErrors(data: Record<string, unknown>) {
  if (Array.isArray(data.errors)) return problemFieldErrors(data.errors);
  return isRecord(data.errors)
    ? (data.errors as Record<string, string[]>)
    : undefined;
}

export function createApiError(response: Response, data: unknown) {
  const message =
    responseMessage(data) ?? (response.statusText || REQUEST_FAILED_MESSAGE);
  return Object.assign(new Error(message), {
    response: { status: response.status, data },
  });
}

export function httpErrorStatus(error: unknown) {
  const status = errorResponse(error)?.status;
  return typeof status === "number" ? status : null;
}

export function handleApiError(error: unknown): ApiErrorDetails {
  const data = errorResponse(error)?.data;
  if (isRecord(data))
    return { message: responseMessage(data), errors: fieldErrors(data) };
  return {
    message: error instanceof Error ? error.message : REQUEST_FAILED_MESSAGE,
  };
}

// Keep already-loaded query data only for retryable transport/server failures.
export function isTransientApiError(error: unknown) {
  const status = httpErrorStatus(error);
  const timeout = 408,
    tooManyRequests = 429,
    serverError = 500;
  return (
    status === null ||
    status === timeout ||
    status === tooManyRequests ||
    status >= serverError
  );
}
