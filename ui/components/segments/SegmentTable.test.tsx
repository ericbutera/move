import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { segmentFixture } from "@/tests/fixtures/segment";
import { expectMarkup } from "@/tests/markup";
import SegmentTable from "./SegmentTable";
vi.mock("@/lib/useSegmentDownload", () => ({
  useSegmentDownload: () => ({
    pending: false,
    failed: false,
    download: vi.fn(),
  }),
}));
vi.mock("next/navigation", () => ({
  useSearchParams: () => new URLSearchParams(),
}));
vi.mock("@/lib/useSegmentMutations", () => ({
  useSegmentMutations: () => ({
    update: {},
    rebuild: {},
    save: vi.fn(),
  }),
}));

test("segment grid uses compact published columns and a per-row action menu", () => {
  const html = renderToStaticMarkup(
    <SegmentTable segments={[segmentFixture]} />,
  );
  expectMarkup(html, [
    "table-zebra",
    "Segment",
    "Type",
    "Format",
    "Efforts",
    "Your PR",
    "1m 30s",
    "53",
    "1.0 mi",
    "Rename segment",
    "hill.gpx",
    "Open actions for Test hill",
    'popover="auto"',
    'href="/segments/analysis?segment_id=segment"',
    'href="/segments/progress?segment_id=segment"',
  ]);
  expect(html).not.toContain('<th scope="col">Manage</th>');
  expect(html).not.toContain("Delete segment");
  expect(html).not.toContain("Edit route");
  expect(html).toContain("Star Test hill");
});

test("uncalculated segment history is not presented as zero", () => {
  const html = renderToStaticMarkup(
    <SegmentTable
      segments={[
        {
          ...segmentFixture,
          statistics: undefined,
          processing_status: "pending",
        },
      ]}
    />,
  );
  expectMarkup(html, ["Matching activity history…", "—"]);
  expect(html).not.toContain("0 efforts");
});

vi.mock("@/lib/useSegmentStar", () => ({
  useSegmentStar: () => ({ pending: false, save: vi.fn() }),
}));
