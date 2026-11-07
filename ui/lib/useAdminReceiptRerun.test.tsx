import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import AdminReceiptRerun from "@/components/admin/AdminReceiptRerun";

const fixture = vi.hoisted(() => ({
  mutate: vi.fn(),
  refetch: vi.fn(),
  invalidate: vi.fn(),
  confirmation: vi.fn(),
}));
vi.mock("./useApi", () => ({
  useApi: () => ({
    useQuery: () => ({
      data: { run_id: "inspected-run", status: "failed", can_rerun: true },
      refetch: fixture.refetch,
    }),
    useMutation: () => ({ mutateAsync: fixture.mutate }),
  }),
}));
vi.mock("./useInvalidateAdmin", () => ({
  useInvalidateAdmin: () => fixture.invalidate,
}));
vi.mock("@/components/admin/AdminConfirm", () => ({
  default: (props: { onConfirm: () => Promise<void> }) => {
    fixture.confirmation(props);
    return null;
  },
}));
vi.mock("react-hot-toast", () => ({ default: { success: vi.fn() } }));

test("rerun posts only the receipt ID and the inspected execution before refreshing", async () => {
  renderToStaticMarkup(
    <AdminReceiptRerun id="receipt-one" onClose={() => undefined} />,
  );
  const props = fixture.confirmation.mock.calls.at(-1)?.[0] as {
    onConfirm: () => Promise<void>;
  };
  await props.onConfirm();
  expect(fixture.mutate).toHaveBeenCalledWith({
    params: { path: { id: "receipt-one" } },
    body: { run_id: "inspected-run" },
  });
  expect(fixture.refetch).toHaveBeenCalledOnce();
  expect(fixture.invalidate).toHaveBeenCalledOnce();
});
