import { expect, test, vi, beforeEach } from "vitest";
import { useWorkflowRuns, useWorkflowHistory } from "./useWorkflowRuns";
import type { ListFilters } from "./useListFilters";

const mocks = vi.hoisted(() => ({
  query: vi.fn(),
  navigation: {
    page: 2,
    cursor: "native-page",
    knownPages: 2,
    navigate: vi.fn(),
    reset: vi.fn(),
  },
}));
vi.mock("./useApi", () => ({ useApi: () => ({ useQuery: mocks.query }) }));
vi.mock("./useCursorPagination", () => ({
  useCursorPagination: () => mocks.navigation,
}));
beforeEach(() => mocks.query.mockReset());

function filters(): ListFilters {
  return {
    fields: [
      { key: "user_id", label: "User ID" },
      { key: "status", label: "Status" },
    ],
    values: { status: "failed" },
    draft: {},
    page: 1,
    perPage: 20,
    filter: vi.fn(),
    change: vi.fn(),
    search: vi.fn(),
    clear: vi.fn(),
    navigate: vi.fn(),
  };
}

test("workflow list uses generated query parameters and exposes indexing capability", () => {
  mocks.query.mockReturnValue({ data: { owner_filters_available: false } });
  const result = useWorkflowRuns(filters());
  expect(mocks.query).toHaveBeenCalledWith(
    "get",
    "/admin/workflows",
    expect.objectContaining({
      params: {
        query: expect.objectContaining({
          page: 2,
          per_page: 20,
          cursor: "native-page",
          status: "failed",
        }),
      },
    }),
  );
  expect(result.displayed.fields[0].disabled).toBe(true);
  expect(result.displayed.fields[1].disabled).toBe(false);
  mocks.query.mockReturnValue({ data: { owner_filters_available: true } });
  expect(useWorkflowRuns(filters()).displayed.fields[0].disabled).toBe(false);
});

test("history is lazy and binds native pagination to the selected exact run", () => {
  const run = { workflow_id: "strava/backfill/import", run_id: "exact-run" };
  useWorkflowHistory(run, false);
  expect(mocks.query).toHaveBeenCalledWith(
    "get",
    "/admin/workflows/{workflow_id}/runs/{run_id}/history",
    {
      params: {
        path: run,
        query: { page: 2, per_page: 20, cursor: "native-page" },
      },
    },
    { enabled: false },
  );
});
