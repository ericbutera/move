import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import SegmentTable from "./SegmentTable";

vi.mock("@/lib/useSegmentMutations", () => ({
  useSegmentMutations: () => ({
    update: { isPending: false, isError: false },
    remove: { isPending: false, isError: false },
    save: vi.fn(),
    deleteSegment: vi.fn(),
  }),
}));

test("saved segment rows show route metadata and accessible management actions", () => {
  const html = renderToStaticMarkup(
    <SegmentTable
      onDeleted={() => undefined}
      segments={[
        {
          id: "connector",
          title: "Connector",
          mode: "dh",
          starred: true,
          original_filename: "connector.gpx",
          format: "gpx",
          distance_meters: 1609.344,
          created_at: "2026-11-03T12:00:00Z",
        },
      ]}
    />,
  );
  for (const value of [
    "Connector",
    "connector.gpx",
    "dh",
    "1.0 mi",
    "Unstar Connector",
    "Edit",
    "Delete",
    'aria-pressed="true"',
  ])
    expect(html).toContain(value);
  expect(html).not.toContain("KOM");
});
