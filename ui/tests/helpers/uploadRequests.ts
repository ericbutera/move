import { vi } from "vitest";
import type { HttpRequest } from "tus-js-client";
import { uploadEndpoint } from "../fixtures/uploads";

export function mockUploadRequest() {
  const xhr = { withCredentials: false };
  const headers = new Headers();
  const request: HttpRequest = {
    getURL: uploadEndpoint,
    getUnderlyingObject: () => xhr,
    getMethod: () => "POST",
    getHeader: (name) => headers.get(name) ?? undefined,
    setHeader: (name, value) => {
      headers.set(name, value);
    },
    setProgressHandler: vi.fn(),
    send: vi.fn(),
    abort: vi.fn(),
  };
  return { request, xhr, headers };
}
