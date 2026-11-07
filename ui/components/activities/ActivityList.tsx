"use client";

import ActivityListItem from "./ActivityListItem";
import ActivityListToolbar from "./ActivityListToolbar";
import ActivityListNotice from "./ActivityListNotice";
import Pagination from "../ui/Pagination";
import { useActivityList } from "@/lib/useActivityList";

export default function ActivityList() {
  const { query, sport, selectSport, activities, pagination } =
    useActivityList();
  const firstPreview = activities.find((activity) => activity.has_preview)?.id;
  return (
    <section className="space-y-4">
      <ActivityListToolbar
        sport={sport}
        loading={query.isFetching}
        onChange={selectSport}
      />
      <ActivityListNotice
        loading={query.isPending}
        error={query.isError}
        empty={activities.length === 0}
      />
      <ul className="space-y-3">
        {activities.map((activity) => (
          <ActivityListItem
            key={activity.id}
            activity={activity}
            eagerPreview={activity.id === firstPreview}
          />
        ))}
      </ul>
      {!query.isPending && !query.isError && <Pagination {...pagination} />}
    </section>
  );
}
