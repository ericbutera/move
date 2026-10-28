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
  return isRecord(data) && typeof data.message === "string"
    ? data.message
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
    return {
      message: responseMessage(data),
      errors: data.errors as ApiErrorDetails["errors"],
    };
  return {
    message: error instanceof Error ? error.message : REQUEST_FAILED_MESSAGE,
  };
}
