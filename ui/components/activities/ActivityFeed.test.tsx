import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityList from "./ActivityList";
import { activityFixture } from "@/tests/fixtures/activity";
import { useActivityList } from "@/lib/useActivityList";

const fixture = vi.hoisted(() => ({ query: vi.fn() }));
vi.mock("@/lib/useApi", () => ({
  useApi: () => ({ useQuery: fixture.query }),
}));
vi.mock("@/lib/useListFilters", () => ({
  useListFilters: () => ({
    values: { sport: "walk", q: "" },
    page: 2,
    perPage: 20,
    filter: vi.fn(),
    navigate: vi.fn(),
  }),
}));

test("activity list uses numbered server pages and renders only the selected page", () => {
  fixture.query.mockReturnValue({
    data: {
      activities: [{ ...activityFixture, title: "Page two ride" }],
      page: 2,
      per_page: 20,
      total: 51,
      total_pages: 3,
    },
    isPending: false,
    isFetching: false,
  });
  const html = renderToStaticMarkup(<ActivityList />);
  expect(html).toContain("Page two ride");
  expect(html).toContain('aria-label="Pagination"');
  expect(html).toContain('aria-current="page"');
  expect(html).not.toContain("Load more");
  expect(fixture.query.mock.calls[0]?.[2]).toEqual({
    params: { query: { page: 2, per_page: 20, q: undefined, sport: "walk" } },
  });
});

test("sport changes use the shared filter navigation that resets the page", () => {
  fixture.query.mockReturnValue({ data: undefined });
  const list = useActivityList();
  expect(list.activities).toEqual([]);
  expect(list.pagination.page).toBe(2);
  expect(list.pagination.total).toBe(0);
});
