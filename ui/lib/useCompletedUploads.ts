"use client";

import { useEffect, useRef } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "./useApi";
import type { UploadReceipt } from "./uploadPresentation";

export function useCompletedUploads(uploads: UploadReceipt[]) {
  const api = useApi();
  const cache = useQueryClient();
  const completed = useRef(new Set<string>());
  useEffect(() => {
    for (const upload of uploads) {
      if (upload.status !== "completed" || !upload.activity_id) continue;
      if (completed.current.has(upload.id)) continue;
      completed.current.add(upload.id);
      void cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/fitness").queryKey,
      });
      void cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/activities/{id}/analysis", {
          params: { path: { id: upload.activity_id } },
        }).queryKey,
      });
      void cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/activities/{id}/route", {
          params: { path: { id: upload.activity_id } },
        }).queryKey,
      });
      void cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/activities").queryKey,
      });
      void cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/activities/{id}", {
          params: { path: { id: upload.activity_id } },
        }).queryKey,
      });
    }
  }, [api, cache, uploads]);
}
