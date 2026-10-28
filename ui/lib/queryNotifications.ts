import type { Query } from "@tanstack/react-query";
import toast from "react-hot-toast";
import { handleApiError, httpErrorStatus } from "./apiErrors";

const QUERY_ERROR_TOAST_THROTTLE_MS = 30_000;

export function showApiErrorToast(error: unknown) {
  const apiError = handleApiError(error);
  if (!apiError.errors && apiError.message) {
    toast.error(apiError.message);
  }
  console.error(`[API Error] ${apiError.message}`, apiError.errors);
}

const queryErrorToastTimes = new Map<string, number>();

export function showQueryError(
  error: unknown,
  query: Pick<Query, "queryHash">,
) {
  if (httpErrorStatus(error) === 401) return;
  const now = Date.now();
  const lastToastAt = queryErrorToastTimes.get(query.queryHash) ?? 0;
  if (now - lastToastAt < QUERY_ERROR_TOAST_THROTTLE_MS) return;
  queryErrorToastTimes.set(query.queryHash, now);
  showApiErrorToast(error);
}
