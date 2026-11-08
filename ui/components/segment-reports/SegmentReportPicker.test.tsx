import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import type { useSegmentReport } from "@/lib/useSegmentReport";
import { segmentFixture } from "@/tests/fixtures/segment";
import SegmentReportPicker from "./SegmentReportPicker";
test("the report picker shows the segment dropdown without grid or pagination controls", () => {
  const state = {
    list: {
      segments: [segmentFixture],
      query: { isPending: false, isError: false, refetch: vi.fn() },
    },
    id: segmentFixture.id,
    query: { data: segmentFixture },
    select: vi.fn(),
  } as unknown as ReturnType<typeof useSegmentReport>;
  const html = renderToStaticMarkup(<SegmentReportPicker state={state} />);
  expect(html).toContain("Choose a segment");
  expect(html).toContain("51 timed efforts");
  for (const text of ["Search", "Per page", "Next", "Previous", "Filters"])
    expect(html).not.toContain(text);
});
test("segment discovery keeps one dropdown row without transient loading paragraphs", () => {
  const state = {
    list: {
      segments: [],
      query: { isPending: true, isFetchingNextPage: true },
    },
    id: "",
    query: {},
    select: vi.fn(),
  } as unknown as ReturnType<typeof useSegmentReport>;
  const html = renderToStaticMarkup(<SegmentReportPicker state={state} />);
  expect(html).not.toContain("<p");
  expect(html).toContain("Choose a segment");
});
