"use client";
import { useMemo } from "react";
import { useApi } from "@/lib/useApi";
import ActivityInteractiveMap from "../activities/ActivityInteractiveMap";
export default function SegmentRouteMap({ id }: { id: string }) {
  const query = useApi().useQuery("get", "/segments/{id}/route", {
    params: { path: { id } },
  });
  const route = useMemo(
    () => ({ parts: [{ points: query.data ?? [] }] }),
    [query.data],
  );
  if (query.isPending) return <p role="status">Loading segment route…</p>;
  if (query.isError)
    return <p role="alert">Segment route could not be loaded.</p>;
  return <ActivityInteractiveMap route={route} title="Segment route" />;
}
