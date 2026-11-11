import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivitySportFilter from "./ActivitySportFilter";
import ActivitySportField from "./ActivitySportField";
import { activityDraft } from "@/lib/activityEdit";
import { activityDetailsFixture } from "@/tests/fixtures/activity";

test("single selector marks one icon option, supports all types and can be disabled", () => {
  const html = renderToStaticMarkup(
    <ActivitySportFilter value="run" onChange={vi.fn()} disabled />,
  );
  expect(html).toContain('aria-label="Activity type: Run"');
  expect(html).toContain('data-icon="person-running"');
  expect(html).toContain('role="menuitemradio"');
  expect(html.match(/aria-checked="true"/g)).toHaveLength(1);
  expect(html).toContain("All activity types");
  expect(html).toContain('disabled=""');
  expect(html).toContain('popover="auto"');
});

test("multi-selector shares icons and exposes checked types with checkbox roles", () => {
  const html = renderToStaticMarkup(
    <ActivitySportFilter
      multiple
      value={["mountain_bike", "run"]}
      onChange={vi.fn()}
      className="w-full"
    />,
  );
  expect(html).toContain('aria-label="Activity type: 2 activity types"');
  expect(html).toContain('aria-label="Activity types"');
  expect(html).toContain('role="menuitemcheckbox"');
  expect(html.match(/aria-checked="true"/g)).toHaveLength(2);
  expect(html).toContain('data-icon="person-running"');
  expect(html).not.toContain('role="menuitemradio"');
});

test("metadata editing uses the same icon selector without an all-types option", () => {
  const html = renderToStaticMarkup(
    <ActivitySportField
      draft={activityDraft(activityDetailsFixture)}
      disabled={false}
      onChange={vi.fn()}
    />,
  );
  expect(html).toContain('popover="auto"');
  expect(html).toContain('role="menuitemradio"');
  expect(html).not.toContain("All activity types");
  expect(html).not.toContain("<select");
});
