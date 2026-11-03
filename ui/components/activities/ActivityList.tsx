"use client";

import Link from "next/link";
import ActivityListItem from "./ActivityListItem";
import ActivityListToolbar from "./ActivityListToolbar";
import ActivityPagination from "./ActivityPagination";
import { useActivityFeed } from "@/lib/useActivityFeed";

export default function ActivityList() {
  const { query, sport, page, navigate } = useActivityFeed();
  return (
    <section className="space-y-4">
      <ActivityListToolbar
        sport={sport}
        loading={query.isFetching}
        onChange={(value) => navigate(value, "sport")}
      />
      {query.isPending && <p role="status">Loading activities…</p>}
      {query.isError && <p role="alert">Activities could not be loaded.</p>}
      {query.data?.activities.length === 0 && (
        <div className="alert bg-base-100 shadow-sm">
          No activities found.{" "}
          <Link className="link" href="/upload">
            Upload an activity
          </Link>
        </div>
      )}
      <ul className="space-y-3">
        {query.data?.activities.map((activity) => (
          <ActivityListItem key={activity.id} activity={activity} />
        ))}
      </ul>
      <ActivityPagination
        page={page}
        loading={query.isFetching}
        next={!!query.data?.next_cursor}
        onPrevious={() => navigate("", "previous")}
        onNext={() => navigate(query.data?.next_cursor ?? "", "next")}
      />
    </section>
  );
}
