"use client";
import { keepPreviousData } from "@tanstack/react-query";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useApi } from "./useApi";
import { useRemainingQueryPages } from "./useRemainingQueryPages";
import {
  progressRange,
  progressToday,
  type ProgressRange,
} from "./segmentProgress";
export function useSegmentProgress(id: string) {
  const location = useProgressLocation();
  const query = useProgressPages(id, location.range, location.date);
  useRemainingQueryPages(query);
  const data = query.data?.pages[0];
  const points = query.data?.pages.flatMap((page) => page.points) ?? [];
  const requested = Math.max(
    1,
    Math.min(10000, Number(location.params.get("page")) || 1),
  );
  const page = Math.min(
    requested,
    Math.max(1, Math.ceil((data?.total ?? 0) / 25)),
  );
  return {
    ...location,
    query,
    data,
    points,
    page,
    visible: points.slice((page - 1) * 25, page * 25),
  };
}
function useProgressPages(id: string, range: ProgressRange, date: string) {
  return useApi().useInfiniteQuery(
    "get",
    "/segments/{id}/progress",
    {
      params: { path: { id }, query: { range, date } },
    },
    {
      enabled: Boolean(id),
      initialPageParam: 1,
      pageParamName: "page",
      placeholderData: keepPreviousData,
      getNextPageParam: (page) =>
        page.page * page.per_page < page.total ? page.page + 1 : undefined,
    },
  );
}
function useProgressLocation() {
  const params = useSearchParams(),
    router = useRouter(),
    pathname = usePathname();
  const range = progressRange(params.get("range"));
  const date = params.get("date") || progressToday();
  function navigate(key: string, value: string) {
    const next = new URLSearchParams(params);
    next.set(key, value);
    if (key === "range") next.set("date", progressToday());
    if (key !== "page") next.delete("page");
    router.replace(pathname + "?" + next, { scroll: false });
  }
  return { params, range, date, navigate };
}
