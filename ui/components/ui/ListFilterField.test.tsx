import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ListFilterField from "./ListFilterField";

test("date filters visibly distinguish their start and end boundaries", () => {
  const html = renderToStaticMarkup(
    <ListFilterField
      field={{ key: "after", label: "Started after", type: "datetime-local" }}
      value=""
      onChange={() => undefined}
    />,
  );
  expect(html).toContain('type="datetime-local"');
  expect(html).toContain(">Started after</span>");
});

test("ordinary search and disabled indexed filters retain shared styling", () => {
  const html = renderToStaticMarkup(
    <ListFilterField
      field={{ key: "user_id", label: "User ID", disabled: true }}
      value=""
      onChange={() => undefined}
    />,
  );
  expect(html).toContain('type="search"');
  expect(html).toContain('disabled=""');
  expect(html).toContain('placeholder="User ID"');
});

test("activity-type fields reuse the icon selector in admin filters", () => {
  const html = renderToStaticMarkup(
    <ListFilterField
      field={{ key: "sport", label: "Activity type", type: "activity-sport" }}
      value="run"
      onChange={() => undefined}
    />,
  );
  expect(html).toContain('aria-label="Activity type: Run"');
  expect(html).toContain('data-icon="person-running"');
  expect(html).toContain('role="menuitemradio"');
  expect(html).not.toContain("<select");
});
