import { format } from "node:util";
import { createApiError, handleApiError } from "@/lib/apiErrors";
import { problemFactory } from "../fixtures/problems";
import { renderWithProviders } from "./providers";
import { mockJsonFetch } from "./http";
import { expectConsoleErrors } from "./console";

export function renderNotificationFailure(problem = problemFactory.build()) {
  const error = createApiError(
    Response.json(problem, { status: problem.status }),
    problem,
  );
  mockJsonFetch(null);
  return {
    error,
    problem,
    ...renderWithProviders(<span />),
  };
}

export function expectNotificationLog(error: unknown) {
  const details = handleApiError(error);
  expectConsoleErrors(format(`[API Error] ${details.message}`, details.errors));
}
