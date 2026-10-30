import { vi } from "vitest";

export function mockJsonFetch(body: unknown) {
  const mock = vi
    .fn<typeof fetch>()
    .mockImplementation(async () => Response.json(body));
  vi.stubGlobal("fetch", mock);
  return mock;
}

export function capturedRequest(
  mock: ReturnType<typeof mockJsonFetch>,
  index = 0,
) {
  return mock.mock.calls.at(index)![0] as Request;
}

export function requestQuery(
  mock: ReturnType<typeof mockJsonFetch>,
  index = 0,
) {
  return new URL(capturedRequest(mock, index).url).searchParams;
}
