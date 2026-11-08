"use client";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useApi } from "./useApi";
import { useRemainingQueryPages } from "./useRemainingQueryPages";
import {
  recentRideYears,
  rideYearBounds,
  rideYearSearch,
} from "./rideYearFilter";
export function useSegmentRideChoices(id: string) {
  const params = useSearchParams(),
    router = useRouter(),
    pathname = usePathname();
  const requested = params.get("year") ?? "";
  const year = recentRideYears().includes(requested) ? requested : "";
  const query = useRidePages(id, year);
  function select(value: string) {
    const next = new URLSearchParams(params);
    if (value) next.set("efforts", value);
    else next.delete("efforts");
    router.replace(pathname + "?" + next, { scroll: false });
  }
  function filter(value: string) {
    router.replace(
      pathname + "?" + rideYearSearch(new URLSearchParams(params), value),
      { scroll: false },
    );
  }
  return {
    query,
    year,
    filter,
    select,
    value: params.get("efforts")?.split(",").filter(Boolean)[0] ?? "",
    efforts: query.data?.pages.flatMap((page) => page.efforts) ?? [],
  };
}

function useRidePages(id: string, year: string) {
  const query = useApi().useInfiniteQuery(
    "get",
    "/segments/{id}/efforts",
    {
      params: {
        path: { id },
        query: { sort: "recent", ...rideYearBounds(year) },
      },
    },
    {
      enabled: Boolean(id),
      initialPageParam: 1,
      pageParamName: "page",
      getNextPageParam: (page) =>
        page.page * page.per_page < page.total ? page.page + 1 : undefined,
    },
  );
  useRemainingQueryPages(query);
  return query;
}
