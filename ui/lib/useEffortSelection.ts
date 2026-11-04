"use client";
import { startTransition, useOptimistic } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { parseSelectedEffortIdsParam } from "./segmentDetail";
export function useEffortSelection() {
  const params = useSearchParams(),
    router = useRouter(),
    pathname = usePathname();
  const [selected, select] = useOptimistic(
    parseSelectedEffortIdsParam(params.get("efforts")),
    (_current, next: string[]) => next,
  );
  function toggle(id: string) {
    const next = selected.includes(id)
      ? selected.filter((value) => value !== id)
      : [...selected, id].slice(0, 8);
    const query = new URLSearchParams(params);
    if (next.length) query.set("efforts", next.join(","));
    else query.delete("efforts");
    startTransition(() => {
      select(next);
      router.replace(`${pathname}?${query}`, { scroll: false });
    });
  }
  return { selected, toggle };
}
