import { beforeEach, expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import AdminReceiptRerun from "./AdminReceiptRerun";

const fixture = vi.hoisted(() => ({
  data: { run_id: "failed-run", status: "failed", can_rerun: true },
  isFetching: false,
  error: null as Error | null,
  mutate: vi.fn(),
  refetch: vi.fn(),
  invalidate: vi.fn(),
}));
vi.mock("@/lib/useApi", () => ({
  useApi: () => ({
    useQuery: () => ({ ...fixture, refetch: fixture.refetch }),
    useMutation: () => ({ mutateAsync: fixture.mutate }),
  }),
}));
vi.mock("@/lib/useInvalidateAdmin", () => ({
  useInvalidateAdmin: () => fixture.invalidate,
}));

beforeEach(() => {
  fixture.data = { run_id: "failed-run", status: "failed", can_rerun: true };
  fixture.isFetching = false;
  fixture.error = null;
});

test("failed import confirmation explains retained data and enables rerun", () => {
  const html = renderToStaticMarkup(
    <AdminReceiptRerun id="receipt-one" onClose={() => undefined} />,
  );
  expect(html).toContain("original delivery and retained activity data");
  expect(html).not.toContain('class="btn btn-primary" disabled=""');
});

test.each(["running", "completed", "cancelled", "terminated", "not_found"])(
  "%s imports cannot be confirmed for rerun",
  (status) => {
    fixture.data = { ...fixture.data, status, can_rerun: false };
    const html = renderToStaticMarkup(
      <AdminReceiptRerun id="receipt-one" onClose={() => undefined} />,
    );
    expect(html).toContain('class="btn btn-primary" disabled=""');
    expect(html).toContain("Only failed or timed-out imports can be rerun.");
    expect(html).not.toContain('class="btn btn-ghost" disabled=""');
  },
);

test("status lookup in progress disables confirmation", () => {
  fixture.isFetching = true;
  const html = renderToStaticMarkup(
    <AdminReceiptRerun id="receipt-one" onClose={() => undefined} />,
  );
  expect(html).toContain('class="btn btn-primary" disabled=""');
});

test("status lookup failures remain visible", () => {
  fixture.error = new Error("Processing status unavailable");
  const html = renderToStaticMarkup(
    <AdminReceiptRerun id="receipt-one" onClose={() => undefined} />,
  );
  expect(html).toContain('role="alert"');
  expect(html).toContain('class="btn btn-primary" disabled=""');
});
