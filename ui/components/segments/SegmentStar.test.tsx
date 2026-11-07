import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import SegmentStar from "./SegmentStar";

vi.mock("@/lib/useSegmentStar", () => ({
  useSegmentStar: () => ({ pending: false, save: vi.fn() }),
}));

test.each([true, false])("segment star exposes saved state: %s", (starred) => {
  const html = renderToStaticMarkup(
    <SegmentStar segment={{ id: "segment", title: "Hill", starred }} />,
  );
  expect(html).toContain(`aria-pressed="${starred}"`);
  expect(html).toContain(`aria-label="${starred ? "Unstar" : "Star"} Hill"`);
  expect(html).toContain(starred ? "text-warning" : "text-base-content/45");
});
