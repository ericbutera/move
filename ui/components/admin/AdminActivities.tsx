"use client";

import { useApi } from "@/lib/useApi";
import { useListFilters } from "@/lib/useListFilters";
import { activityFilters } from "@/lib/adminFilters";
import { parseActivitySport } from "@/lib/activitySports";
import GenericList from "../ui/GenericList";
import { activityColumns } from "./activityColumns";

function sourceFilter(value: string) {
  return value === "file" || value === "strava" || value === "garmin"
    ? value
    : undefined;
}

export default function AdminActivities() {
  const filters = useListFilters(activityFilters);
  const api = useApi();
  const query = api.useQuery("get", "/admin/activities", {
    params: {
      query: {
        page: filters.page,
        per_page: filters.perPage,
        q: filters.values.q || undefined,
        user_id: filters.values.user_id || undefined,
        sport: parseActivitySport(filters.values.sport),
        source: sourceFilter(filters.values.source),
      },
    },
  });
  return (
    <GenericList
      title="Activities"
      filters={filters}
      query={query}
      rows={query.data?.activities ?? []}
      total={query.data?.total}
      rowKey={(row) => row.id}
      columns={activityColumns}
      emptyMessage="No activities found matching criteria."
    />
  );
}
