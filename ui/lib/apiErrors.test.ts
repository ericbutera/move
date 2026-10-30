import { expect, it } from "vitest";
import { createApiError, handleApiError, httpErrorStatus } from "./apiErrors";
import { problemFactory } from "../tests/fixtures";

it("groups problem details by input field", () => {
  const problem = problemFactory.build();
  const response = Response.json(problem, { status: 422 });
  const error = createApiError(response, problem);

  expect(handleApiError(error)).toEqual({
    message: problem.detail,
    errors: { allow_duplicates: ["expected boolean"] },
  });
  expect(httpErrorStatus(error)).toBe(422);
});

it("uses the problem title when there is no detail", () => {
  const problem = problemFactory.build({ detail: undefined });
  const error = createApiError(
    Response.json(problem, { status: 422 }),
    problem,
  );
  expect(error.message).toBe(problem.title);
});
