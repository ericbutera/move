import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import SegmentSplitRideLink from "./SegmentSplitRideLink";
test("the selected ride opens through an accessible Font Awesome eye button", () => {
  const html = renderToStaticMarkup(<SegmentSplitRideLink activityId="ride" />);
  expect(html).toContain('href="/activities/ride"');
  expect(html).toContain('aria-label="View selected ride"');
  expect(html).toContain('title="View selected ride"');
  expect(html).toContain('data-icon="eye"');
  expect(html).toContain("btn-square");
  expect(html).not.toContain(">View selected ride<");
});
test("the unresolved ride keeps the same icon button disabled", () => {
  const html = renderToStaticMarkup(<SegmentSplitRideLink />);
  expect(html).toContain('disabled=""');
  expect(html).toContain('aria-label="View selected ride"');
  expect(html).toContain('data-icon="eye"');
  expect(html).not.toContain("href=");
  expect(html).not.toContain(">View selected ride<");
});
