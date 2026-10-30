import type { useActivities } from "@/lib/activities/useActivities";
import LoadingCard from "../ui/LoadingCard";
import RetryNotice from "../ui/RetryNotice";
import ActivityRow from "./ActivityRow";

type Props = { query: ReturnType<typeof useActivities> };

export default function ActivityRows({ query }: Props) {
  const rows = query.data?.pages.flatMap((page) => page.items ?? []) ?? [];
  return (
    <div className="space-y-3" aria-busy={query.isFetching}>
      {query.isPending && <LoadingCard />}
      {query.isError && (
        <RetryNotice onRetry={() => void query.refetch()} label="Retry list">
          Could not load activities.
        </RetryNotice>
      )}
      {query.isSuccess && rows.length === 0 && (
        <div className="alert bg-base-100 shadow-sm">
          <span>
            No activities yet. Upload a GPX, TCX, or FIT file to seed your
            stream, or choose another activity type.
          </span>
        </div>
      )}
      <ul className="space-y-3">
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
