import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { effortAttempt } from "@/tests/fixtures/effort";
import { expectMarkup } from "@/tests/markup";
import SegmentEffortCompare from "./SegmentEffortCompare";

test("reserves the comparison marker slot before an unselected plus control", () => {
  const html = renderToStaticMarkup(
    <SegmentEffortCompare
      effort={effortAttempt("ride")}
      selection={{ selected: [], toggle: vi.fn() }}
    />,
  );
  expectMarkup(html, [
    'aria-label="Add ride to comparison"',
    'aria-pressed="false"',
    'data-icon="plus"',
  ]);
  expect(html).toMatch(/<span aria-hidden="true"[^>]*><\/span><button/u);
});

test("fills the same marker slot and shows a minus control for a selected ride", () => {
  const html = renderToStaticMarkup(
    <SegmentEffortCompare
      effort={effortAttempt("ride")}
      selection={{ selected: ["other", "ride"], toggle: vi.fn() }}
    />,
  );
  expectMarkup(html, [
    'aria-label="Remove ride from comparison"',
    'aria-pressed="true"',
    'data-icon="minus"',
  ]);
  expect(html).toMatch(/<span aria-hidden="true"[^>]*>2<\/span><button/u);
});

test.each(["untimed", "full"])(
  "preserves the disabled %s comparison control",
  (mode) => {
    const effort = {
      ...effortAttempt("ride"),
      duration_seconds: mode === "untimed" ? null : 20,
    };
    const selected =
      mode === "full"
        ? Array.from({ length: 8 }, (_, index) => String(index))
        : [];
    const html = renderToStaticMarkup(
      <SegmentEffortCompare
        effort={effort}
        selection={{ selected, toggle: vi.fn() }}
      />,
    );
    expect(html).toContain('disabled=""');
  },
);
