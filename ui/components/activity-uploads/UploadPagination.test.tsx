import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import UploadHistory from "./UploadHistory";

const fixture = vi.hoisted(() => ({ read: vi.fn() }));
vi.mock("@/lib/useApi", () => ({ useApi: () => ({ useQuery: fixture.read }) }));
vi.mock("@/lib/useCompletedUploads", () => ({
  useCompletedUploads: () => undefined,
}));
vi.mock("@/lib/useCursorPagination", () => ({
  useCursorPagination: () => ({
    page: 2,
    cursor: "second-page",
    knownPages: 2,
    navigate: vi.fn(),
  }),
}));

test("upload history requests one cursor page and uses numbered navigation", () => {
  fixture.read.mockReturnValue({
    data: {
      next_cursor: "third-page",
      uploads: [
        {
          id: "upload",
          filename: "second-page.fit",
          size_bytes: 42,
          created_at: "2026-11-03T12:00:00Z",
          status: "completed",
          activity_id: null,
          message: null,
        },
      ],
    },
  });
  const html = renderToStaticMarkup(<UploadHistory />);
  expect(html).toContain("second-page.fit");
  expect(html).toContain('aria-label="Pagination"');
  expect(html).toContain('aria-label="3"');
  expect(html).not.toContain("Older uploads");
  expect(fixture.read.mock.calls[0]?.[2]).toEqual({
    params: { query: { limit: 25, cursor: "second-page" } },
  });
});
