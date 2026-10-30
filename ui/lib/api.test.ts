import { beforeEach, expect, it } from "vitest";
import { fetchWithRequestContext } from "./api";
import {
  identityRequestFactory,
  identityRequestURL,
  formRequestFactory,
  apiErrorFactory,
  problemFactory,
  apiErrorResponseInit,
} from "../tests/fixtures";
import { mockJsonFetch } from "../tests/helpers/http";

let fetchMock: ReturnType<typeof mockJsonFetch>;
beforeEach(() => {
  fetchMock = mockJsonFetch({});
});

function forwardedRequest(): Request {
  const [request] = fetchMock.mock.calls[0];
  expect(request).toBeInstanceOf(Request);
  return request as Request;
}

it("defaults body requests to JSON", async () => {
  await fetchWithRequestContext(
    identityRequestURL(),
    identityRequestFactory.build(),
  );
  const request = forwardedRequest();
  expect(request.method).toBe("POST");
  expect(request.headers.get("content-type")).toBe("application/json");
});

it("preserves headers from Request inputs", async () => {
  await fetchWithRequestContext(
    new Request(
      identityRequestURL(),
      identityRequestFactory.build({
        headers: { "Content-Type": "application/json" },
      }),
    ),
  );
  const request = forwardedRequest();
  expect(request.method).toBe("POST");
  expect(request.headers.get("content-type")).toBe("application/json");
});

it("preserves multipart form encoding", async () => {
  await fetchWithRequestContext(
    identityRequestURL(),
    formRequestFactory.build(),
  );
  expect(forwardedRequest().headers.get("content-type")).toMatch(
    /^multipart\/form-data\b/,
  );
});

it("reports API error details", async () => {
  const data = apiErrorFactory.build();
  fetchMock.mockResolvedValue(Response.json(data, apiErrorResponseInit));
  await expect(
    fetchWithRequestContext(
      identityRequestURL(),
      identityRequestFactory.build(),
    ),
  ).rejects.toMatchObject({
    message: data.message,
    response: { status: apiErrorResponseInit.status, data },
  });
});

it("reads application/problem+json responses", async () => {
  const data = problemFactory.build();
  fetchMock.mockResolvedValue(
    Response.json(data, {
      status: 422,
      headers: { "Content-Type": "application/problem+json" },
    }),
  );
  await expect(
    fetchWithRequestContext(identityRequestURL(), { method: "POST" }),
  ).rejects.toMatchObject({
    message: data.detail,
    response: { status: 422, data },
  });
});
