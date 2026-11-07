import { beforeEach, expect, test, vi } from "vitest";
import { requireAdmin } from "./requireAdmin";
const mocks = vi.hoisted(() => ({
  post: vi.fn(),
  client: vi.fn(),
  headers: vi.fn(),
  notFound: vi.fn(() => {
    throw new Error("not found");
  }),
}));
vi.mock("openapi-fetch", () => ({ default: mocks.client }));
vi.mock("next/headers", () => ({ headers: mocks.headers }));
vi.mock("next/navigation", () => ({ notFound: mocks.notFound }));
vi.mock("./serverApi", () => ({ apiBaseUrls: () => ["http://api.test/api"] }));
beforeEach(() => {
  vi.clearAllMocks();
  mocks.client.mockReturnValue({ POST: mocks.post });
  mocks.headers.mockResolvedValue(
    new Headers({
      "x-forwarded-access-token": "verified-by-api",
      "x-admin": "true",
    }),
  );
});
test("admin routing uses the verified API profile and forwards only authentication", async () => {
  mocks.post.mockResolvedValue({ data: { is_admin: true } });
  await requireAdmin();
  expect(mocks.post).toHaveBeenCalledWith("/auth/identity");
  const options = mocks.client.mock.calls[0][0];
  expect(options.cache).toBe("no-store");
  expect(options.headers.get("x-forwarded-access-token")).toBe(
    "verified-by-api",
  );
  expect(options.headers.has("x-admin")).toBe(false);
});
test.each([{ is_admin: false }, undefined])(
  "admin routing rejects a non-admin or missing verified profile",
  async (data) => {
    mocks.post.mockResolvedValue({ data });
    await expect(requireAdmin()).rejects.toThrow("not found");
  },
);
