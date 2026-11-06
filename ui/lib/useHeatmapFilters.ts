"use client";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import toast from "react-hot-toast";
import { useHeatmapMetadata } from "./useHeatmapMetadata";
export function useHeatmapFilters() {
  const params = useSearchParams(),
    router = useRouter(),
    pathname = usePathname();
  const filters = {
    sport: params.get("sport") ?? "",
    from: params.get("from") ?? "",
    to: params.get("to") ?? "",
  };
  const query = useHeatmapMetadata(filters);
  function update(values: Record<string, string>) {
    const next = new URLSearchParams(window.location.search);
    for (const [key, value] of Object.entries(values)) {
      if (value) next.set(key, value);
      else next.delete(key);
    }
    router.replace(`${pathname}?${next}`, { scroll: false });
  }
  async function refresh() {
    const result = await query.refetch();
    if (!result.isError) toast.success("Heatmap refreshed.");
  }
  return {
    query,
    refresh,
    filters,
    set: (key: string, value: string) => update({ [key]: value }),
    update,
    tileQuery: new URLSearchParams(
      Object.fromEntries(Object.entries(filters).filter(([, value]) => value)),
    ).toString(),
  };
}
