"use client";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useApi } from "./useApi";
export function useHeatmapFilters() {
  const params = useSearchParams(),
    router = useRouter(),
    pathname = usePathname();
  const filters = {
    sport: params.get("sport") ?? "",
    from: params.get("from") ?? "",
    to: params.get("to") ?? "",
  };
  const query = useApi().useQuery("get", "/maps/heatmap", {
    params: {
      query: {
        sport: filters.sport || undefined,
        from: filters.from || undefined,
        to: filters.to || undefined,
      },
    },
  });
  function set(key: string, value: string) {
    const next = new URLSearchParams(params);
    if (value) next.set(key, value);
    else next.delete(key);
    router.replace(`${pathname}?${next}`, { scroll: false });
  }
  return {
    query,
    filters,
    set,
    tileQuery: new URLSearchParams(
      Object.fromEntries(Object.entries(filters).filter(([, value]) => value)),
    ).toString(),
  };
}
