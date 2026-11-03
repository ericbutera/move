"use client";

import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { parseActivitySport } from "./activitySports";

export function useActivitySport() {
  const router = useRouter();
  const pathname = usePathname();
  const search = useSearchParams();
  const sport = parseActivitySport(search.get("sport"));
  function selectSport(value: string) {
    const params = new URLSearchParams(search);
    params.delete("cursor");
    params.delete("sport");
    if (value) params.set("sport", value);
    const suffix = params.toString();
    router.push(suffix ? `${pathname}?${suffix}` : pathname, { scroll: false });
  }
  return { sport, selectSport };
}
