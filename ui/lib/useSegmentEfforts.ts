"use client";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useApi } from "./useApi";
export type EffortSort = "recent" | "fastest" | "awards" | "overall";
export function useSegmentEfforts(id: string) {
  const params = useSearchParams(),
    router = useRouter(),
    pathname = usePathname();
  const page = Math.max(1, Math.min(10000, Number(params.get("page")) || 1));
  const mode = params.get("sort");
  const sort: EffortSort =
    mode === "fastest" || mode === "awards" || mode === "overall"
      ? mode
      : "recent";
  const dateRange = {
    from: params.get("from") ?? "",
    to: params.get("to") ?? "",
  };
  const queryDateRange = sort === "overall" ? { from: "", to: "" } : dateRange;
  const query = useApi().useQuery("get", "/segments/{id}/efforts", {
    params: {
      path: { id },
      query: {
        page,
        sort,
        from: queryDateRange.from || undefined,
        to: queryDateRange.to || undefined,
      },
    },
  });
  function navigate(values: Record<string, string>) {
    const search = updatedEffortSearch(params, values);
    router.replace(search ? pathname + "?" + search : pathname, {
      scroll: false,
    });
  }
  return { query, page, sort, dateRange, navigate };
}

function updatedEffortSearch(
  params: URLSearchParams,
  values: Record<string, string>,
) {
  const next = new URLSearchParams(params);
  for (const [key, value] of Object.entries(values)) {
    if (value) next.set(key, value);
    else next.delete(key);
  }
  if (Object.keys(values).some((key) => key !== "page" && key !== "efforts")) {
    next.delete("page");
  }
  return next.toString();
}
