import { renderToStaticMarkup } from "react-dom/server";
import { adminActivityFixture } from "@/tests/fixtures/admin";
import { expect, test } from "vitest";
import { userColumns } from "./userColumns";
import { activityColumns } from "./activityColumns";
import { flagColumns } from "./flagColumns";
import { receiptColumns } from "./receiptColumns";
import { connectionColumns } from "./connectionColumns";

test("every admin grid puts its action controls after all data and date columns", () => {
  for (const columns of [
    userColumns,
    activityColumns,
    flagColumns,
    receiptColumns,
    connectionColumns,
  ]) {
    expect(columns.at(-1)?.key).toBe("actions");
    expect(columns.filter((column) => column.key === "actions")).toHaveLength(
      1,
    );
  }
  expect(userColumns.at(-2)?.key).toBe("created");
  expect(activityColumns.at(-2)?.key).toBe("created");
  expect(receiptColumns.at(-2)?.key).toBe("when");
  expect(connectionColumns.at(-2)?.key).toBe("connected");
});

test("feature flag actions follow its saved update time", () => {
  expect(flagColumns.map((column) => column.key)).toEqual([
    "key",
    "enabled",
    "updated",
    "actions",
  ]);
});

test.each(["Rider", ""])(
  "activity user %s links to the owner with a name or ID fallback",
  (userName) => {
    const column = activityColumns.find((column) => column.key === "user");
    const html = renderToStaticMarkup(
      column?.render({ ...adminActivityFixture, user_name: userName }),
    );
    expect(html).toContain(
      `href="/admin/users?q=${adminActivityFixture.user_id}"`,
    );
    expect(html).toContain(`title="${adminActivityFixture.user_id}"`);
    expect(html).toContain(`>${userName || adminActivityFixture.user_id}</a>`);
  },
);
