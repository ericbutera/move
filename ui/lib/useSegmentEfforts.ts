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
  const query = useApi().useQuery("get", "/segments/{id}/efforts", {
    params: {
      path: { id },
      query: {
        page,
        sort,
        from: sort === "overall" ? undefined : params.get("from") || undefined,
        to: sort === "overall" ? undefined : params.get("to") || undefined,
      },
    },
  });
  function navigate(key: string, value: string) {
    const next = new URLSearchParams(params);
    if (value) next.set(key, value);
    else next.delete(key);
    if (key !== "page" && key !== "efforts") next.delete("page");
    router.replace(`${pathname}?${next}`, { scroll: false });
  }
  return { query, page, sort, navigate };
}
