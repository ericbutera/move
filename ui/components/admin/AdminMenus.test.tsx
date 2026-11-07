import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { adminActivityFixture } from "@/tests/fixtures/admin";
import AdminActivityMenu from "./AdminActivityMenu";
import AdminReceiptActions from "./AdminReceiptActions";
import AdminDisconnect from "./AdminDisconnect";
import FlagToggle from "./FlagToggle";
import AdminFlagMenu from "./AdminFlagMenu";

vi.mock("@/lib/useAdminDisconnect", () => ({
  useAdminDisconnect: () => vi.fn(),
}));
vi.mock("@/lib/useApi", () => ({
  useApi: () => ({
    useMutation: () => ({ isPending: false, mutateAsync: vi.fn() }),
  }),
}));
vi.mock("@/lib/useInvalidateAdmin", () => ({
  useInvalidateAdmin: () => vi.fn(),
}));

const flag = {
  key: "feature-one",
  enabled: true,
  updated_at: "2026-01-05T19:05:00Z",
};

test("activity gear menu retains processing actions and moves owner navigation to the grid", () => {
  const html = renderToStaticMarkup(
    <AdminActivityMenu
      activity={adminActivityFixture}
      onDetails={() => undefined}
      onAction={() => undefined}
    />,
  );
  expect(html).toContain('data-icon="gear"');
  expect(html).toContain('aria-label="Open actions for Morning ride"');
  for (const label of ["View details", "Reprocess", "Rebuild", "Delete"])
    expect(html).toContain(label);
  expect(html).not.toContain("View owner");
  expect(html).not.toContain("/admin/users");
});

test("receipt gear menu exposes inspection", () => {
  const html = renderToStaticMarkup(
    <AdminReceiptActions
      receipt={{
        id: "receipt-one",
        delivery_id: "delivery-one",
        event_id: "event-one",
        app_id: "move",
        user_id: "owner-one",
        accepted: true,
        workflow_id: "workflow-one",
        payload_sha256: "checksum",
        created_at: flag.updated_at,
      }}
    />,
  );
  expect(html).toContain('data-icon="gear"');
  expect(html).toContain('aria-label="Open actions for delivery delivery-one"');
  expect(html).toContain("Inspect");
  expect(html).toContain("Rerun");
});

test("Strava gear menu exposes disconnect without opening its confirmation", () => {
  const html = renderToStaticMarkup(
    <AdminDisconnect
      connection={{
        id: "connection-one",
        user_id: "owner-one",
        name: "Rider",
        email: "rider@example.test",
        athlete_id: 7,
        backfill_pending: false,
        connected_at: flag.updated_at,
      }}
    />,
  );
  expect(html).toContain('data-icon="gear"');
  expect(html).toContain('aria-label="Open actions for rider@example.test"');
  expect(html).toContain("Disconnect Strava");
  expect(html).not.toContain("<dialog");
});

test.each([true, false])(
  "flag gear menu offers the opposite of enabled=%s",
  (enabled) => {
    const html = renderToStaticMarkup(
      <FlagToggle flag={{ ...flag, enabled }} />,
    );
    expect(html).toContain('data-icon="gear"');
    expect(html).toContain('aria-label="Open actions for feature-one"');
    expect(html).toContain(
      enabled ? "Disable feature flag" : "Enable feature flag",
    );
  },
);

test("flag menu disables changes during a pending update", () => {
  const html = renderToStaticMarkup(
    <AdminFlagMenu flag={flag} pending onToggle={() => undefined} />,
  );
  expect(html).toContain('disabled=""');
});
