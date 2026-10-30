import type { useActivities } from "@/lib/activities/useActivities";
import RetryNotice from "../ui/RetryNotice";
import ActivityRow from "./ActivityRow";

type Props = { query: ReturnType<typeof useActivities> };

export default function ActivityRows({ query }: Props) {
  const rows = query.data?.pages.flatMap((page) => page.items ?? []) ?? [];
  return (
    <div aria-busy={query.isFetching}>
      {query.isPending && <p role="status">Loading activities…</p>}
      {query.isError && (
        <RetryNotice onRetry={() => void query.refetch()} label="Retry list">
          Could not load activities.
        </RetryNotice>
      )}
      {query.isSuccess && rows.length === 0 && (
        <p>
          No activities yet. Upload a recording to get started, or choose
          another sport.
        </p>
      )}
      <ul>
        {rows.map((activity) => (
          <ActivityRow key={activity.id} activity={activity} />
        ))}
      </ul>
      {query.hasNextPage && (
        <button
          className="btn mt-4"
          disabled={query.isFetching}
          onClick={() => void query.fetchNextPage()}
        >
          Load more
        </button>
      )}
    </div>
  );
}
