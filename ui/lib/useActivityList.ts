"use client";

import { useApi } from "./useApi";
import { parseActivitySport } from "./activitySports";
import { useListFilters } from "./useListFilters";

const fields = [
  { key: "sport", label: "Sport" },
  { key: "q", label: "Search activities" },
];

export function useActivityList() {
  const filters = useListFilters(fields);
  const sport = parseActivitySport(filters.values.sport);
  const query = useApi().useQuery("get", "/activities", {
    params: {
      query: {
        page: filters.page,
        per_page: filters.perPage,
        q: filters.values.q || undefined,
        sport,
      },
    },
  });
  return {
    query,
    sport,
    selectSport: (value: string) => filters.filter("sport", value),
    activities: query.data?.activities ?? [],
    pagination: {
      page: query.data?.page ?? filters.page,
      perPage: query.data?.per_page ?? filters.perPage,
      total: query.data?.total ?? 0,
      disabled: query.isFetching,
      onPageChange: filters.navigate,
    },
  };
}
