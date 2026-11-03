import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import SegmentListNotice from "./SegmentListNotice";

const empty = {
  pending: false,
  error: false,
  empty: true,
  filtered: false,
  onRetry: () => undefined,
};

test("segment list distinguishes first upload, filtered empty results, loading and recoverable errors", () => {
  expect(renderToStaticMarkup(<SegmentListNotice {...empty} />)).toContain(
    "Import a route file",
  );
  expect(
    renderToStaticMarkup(<SegmentListNotice {...empty} filtered />),
  ).toContain("match these filters");
  const loading = renderToStaticMarkup(
    <SegmentListNotice {...empty} pending />,
  );
  expect(loading).toContain("Loading segments");
  expect(loading).not.toContain("No segments yet");
  const error = renderToStaticMarkup(<SegmentListNotice {...empty} error />);
  expect(error).toContain("Try again");
  expect(error).not.toContain("No segments yet");
});
