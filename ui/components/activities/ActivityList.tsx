"use client";

import ActivityListItem from "./ActivityListItem";
import { useApi } from "@/lib/useApi";

export default function ActivityList() {
  const api = useApi();
  const query = api.useInfiniteQuery(
    "get",
    "/activities",
    {
      params: { query: { limit: 25 } },
    },
    {
      initialPageParam: "",
      pageParamName: "cursor",
      getNextPageParam: (page) => page.next_cursor || undefined,
    },
  );
  if (query.isPending) return <p role="status">Loading activities…</p>;
  if (query.isError) return <p role="alert">Activities could not be loaded.</p>;
  const activities = query.data.pages.flatMap((page) => page.activities);
  return (
    <div className="flex flex-col gap-4">
      {activities.length === 0 && (
        <p>Your saved activities will appear here after processing.</p>
      )}
      <ul className="flex flex-col gap-3">
        {activities.map((activity) => (
          <ActivityListItem key={activity.id} activity={activity} />
        ))}
      </ul>
      {query.hasNextPage && (
        <button
          className="btn"
          disabled={query.isFetchingNextPage}
          onClick={() => void query.fetchNextPage()}
        >
          Load more
        </button>
      )}
    </div>
  );
}
