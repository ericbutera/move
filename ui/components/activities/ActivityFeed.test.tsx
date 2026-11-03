import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityList from "./ActivityList";
import { activityFixture } from "@/tests/fixtures/activity";

const fixture = vi.hoisted(() => ({ infinite: vi.fn() }));
vi.mock("@/lib/useApi", () => ({
  useApi: () => ({
    useInfiniteQuery: fixture.infinite,
    useQuery: () => ({ data: undefined, isPending: false }),
  }),
}));
vi.mock("@/lib/useActivitySport", () => ({
  useActivitySport: () => ({ sport: "walk", selectSport: () => undefined }),
}));

test("only the activity feed appends cursor pages and offers infinite/manual loading", () => {
  fixture.infinite.mockReturnValue({
    data: {
      pages: [
        {
          activities: [{ ...activityFixture, id: "one", title: "First ride" }],
        },
        {
          activities: [{ ...activityFixture, id: "two", title: "Second ride" }],
        },
      ],
    },
    hasNextPage: true,
    fetchNextPage: vi.fn(),
  });
  const html = renderToStaticMarkup(<ActivityList />);
  expect(html).toContain("First ride");
  expect(html).toContain("Second ride");
  expect(html).toContain("Load more");
  expect(html).not.toContain('aria-label="Pagination"');
  expect(fixture.infinite.mock.calls[0]?.[2]).toEqual({
    params: { query: { limit: 10, sport: "walk" } },
  });
});
