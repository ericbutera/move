import { expect, it } from "vitest";
import { apiClient } from "./apiClient";
import { appConfigFactory, authProfileFactory } from "../tests/fixtures";
import { mockJsonFetch } from "../tests/helpers/http";

it("synchronizes identity with the typed bodyless operation and shared fetch", async () => {
  const profile = authProfileFactory.build();
  const fetchMock = mockJsonFetch(profile);
  const baseUrl = appConfigFactory.build().API_URL;
  const { data } = await apiClient(baseUrl).POST("/auth/identity");

  expect(data).toEqual(profile);
  const [request, init] = fetchMock.mock.calls[0];
  expect(request).toBeInstanceOf(Request);
  expect((request as Request).url).toBe(baseUrl + "/auth/identity");
  expect((request as Request).body).toBeNull();
  expect(init?.credentials).toBe("include");
});
