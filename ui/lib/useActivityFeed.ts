"use client";

import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useApi } from "./useApi";
import { parseActivitySport } from "./activitySports";

export function useActivityFeed() {
  const api = useApi();
  const router = useRouter();
  const pathname = usePathname();
  const search = useSearchParams();
  const cursors = search.getAll("cursor");
  const sport = parseActivitySport(search.get("sport"));
  const query = api.useQuery("get", "/activities", {
    params: { query: { limit: 10, cursor: cursors.at(-1), sport } },
  });
  function navigate(value: string, direction: "sport" | "next" | "previous") {
    const params = new URLSearchParams(search);
    params.delete("cursor");
    if (direction === "sport") {
      params.delete("sport");
      if (value) params.set("sport", value);
    } else {
      const pages =
        direction === "next" ? [...cursors, value] : cursors.slice(0, -1);
      pages.forEach((cursor) => params.append("cursor", cursor));
    }
    const suffix = params.toString();
    router.push(suffix ? `${pathname}?${suffix}` : pathname, { scroll: false });
  }
  return { query, sport, page: cursors.length + 1, navigate };
}
