import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { useSegmentDownload } from "@/lib/useSegmentDownload";
import { segmentFixture } from "@/tests/fixtures/segment";
import SegmentDownloadAction from "./SegmentDownloadAction";
vi.mock("@/lib/useSegmentDownload", () => ({ useSegmentDownload: vi.fn() }));
test.each([
  { pending: false, failed: false, label: "Download segment" },
  { pending: true, failed: false, label: "Preparing download…" },
  {
    pending: false,
    failed: true,
    label: "Could not download this segment. Try again.",
  },
])("download action shows $label", ({ pending, failed, label }) => {
  vi.mocked(useSegmentDownload).mockReturnValue({
    pending,
    failed,
    download: vi.fn(),
  });
  const html = renderToStaticMarkup(
    <SegmentDownloadAction segment={segmentFixture} />,
  );
  expect(html).toContain(label);
  expect(html.includes('disabled=""')).toBe(pending);
  expect(html.includes('role="alert"')).toBe(failed);
});
