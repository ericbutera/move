import { renderToStaticMarkup } from "react-dom/server";
import { expect, test, vi } from "vitest";
import ArchiveStatus from "./ArchiveStatus";
const state = vi.hoisted(() => ({ isFetching: true }));
vi.mock("@/lib/useArchiveImport", () => ({
  useArchiveImport: () => ({
    query: {
      data: {
        filename: "history.zip",
        status: "running",
        message: "Importing activities…",
      },
      ...state,
    },
    refresh: vi.fn(),
  }),
}));
test("manual refresh shows activity without offering a second import", () => {
  const html = renderToStaticMarkup(<ArchiveStatus id="archive" />);
  expect(html).toContain("Refreshing…");
  expect(html).toContain("Importing activities…");
  expect(html).toContain("disabled");
  expect(html).not.toContain("Rerun retained ZIP");
});
