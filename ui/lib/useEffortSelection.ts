"use client";
import { startTransition, useOptimistic } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useApi } from "./useApi";
import { initialEffortSelection, toggleEffort } from "./effortSelection";
export function useEffortSelection(id: string) {
  const params = useSearchParams(),
    router = useRouter(),
    pathname = usePathname();
  const defaults = useApi().useQuery(
    "get",
    "/segments/{id}/efforts",
    {
      params: { path: { id }, query: { page: 1, sort: "recent" } },
    },
    { enabled: !params.has("efforts") },
  );
  const initial = initialEffortSelection(
    params.get("efforts"),
    defaults.data?.efforts ?? [],
  );
  const [selected, select] = useOptimistic(
    initial,
    (_current, next: string[]) => next,
  );
  function toggle(effortID: string) {
    const next = toggleEffort(selected, effortID);
    const query = new URLSearchParams(params);
    query.set("efforts", next.join(","));
    startTransition(() => {
      select(next);
      router.replace(pathname + "?" + query, { scroll: false });
    });
  }
  return {
    selected,
    toggle,
    isLoading: !params.has("efforts") && defaults.isPending,
    isError: !params.has("efforts") && defaults.isError,
  };
}
