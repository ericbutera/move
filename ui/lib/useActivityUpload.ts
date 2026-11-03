"use client";

import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "./useApi";
import {
  activityUploadRequest,
  queueUpload,
  type UploadMessage,
} from "./uploadPresentation";

export function useActivityUpload() {
  const api = useApi();
  const cache = useQueryClient();
  const mutation = api.useMutation("post", "/uploads/activities");
  const [isPending, setPending] = useState(false);
  const [messages, setMessages] = useState<UploadMessage[]>([]);
  async function uploadFiles(files: File[]) {
    setPending(true);
    setMessages([]);
    for (const file of files) {
      const message = await queueUpload(file, (file) =>
        mutation.mutateAsync(activityUploadRequest(file)),
      );
      setMessages((current) => [...current, message]);
      await cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/uploads/activities").queryKey,
      });
    }
    setPending(false);
  }
  return { uploadFiles, isPending, messages };
}
