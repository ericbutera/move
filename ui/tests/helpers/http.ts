import { vi } from "vitest";

export function mockJsonFetch(body: unknown) {
  const mock = vi
    .fn<typeof fetch>()
    .mockImplementation(async () => Response.json(body));
  vi.stubGlobal("fetch", mock);
  return mock;
}
