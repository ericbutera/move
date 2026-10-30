import { expect, it } from "vitest";
import { apiClient } from "./apiClient";
import { appConfigFactory, authProfileFactory } from "../tests/fixtures";
import { capturedRequest, mockJsonFetch } from "../tests/helpers/http";

it("synchronizes identity with the typed bodyless operation and shared fetch", async () => {
  const profile = authProfileFactory.build();
  const fetchMock = mockJsonFetch(profile);
  const baseUrl = appConfigFactory.build().API_URL;
  const { data } = await apiClient(baseUrl).POST("/auth/identity");

  expect(data).toEqual(profile);
  const request = capturedRequest(fetchMock);
  expect(request).toBeInstanceOf(Request);
  expect(request.url).toBe(baseUrl + "/auth/identity");
  expect(request.body).toBeNull();
  expect(fetchMock.mock.calls[0][1]?.credentials).toBe("include");
});
