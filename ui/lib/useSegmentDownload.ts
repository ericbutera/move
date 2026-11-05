"use client";
import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "./useApi";
import { downloadSegmentGpx } from "./segmentGpx";
import type { Segment } from "./segments";
export function useSegmentDownload(segment: Segment) {
  const api = useApi(),
    cache = useQueryClient();
  const [pending, setPending] = useState(false),
    [failed, setFailed] = useState(false);
  async function download() {
    if (pending) return;
    setPending(true);
    setFailed(false);
    try {
      const points = await cache.fetchQuery(
        api.queryOptions("get", "/segments/{id}/route", {
          params: { path: { id: segment.id } },
        }),
      );
      downloadSegmentGpx(segment, points ?? []);
    } catch {
      setFailed(true);
    } finally {
      setPending(false);
    }
  }
  return { pending, failed, download };
}
