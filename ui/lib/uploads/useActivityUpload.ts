"use client";

import type { ImportCommand } from "../activities/types";
import { useEffect, useRef, useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { uploadActivity } from "./activityUpload";
import { useConfig } from "../config-context";

export function useActivityUpload(
  userID: string,
  onUploaded: (command: ImportCommand) => void,
) {
  const { API_URL } = useConfig();
  const [progress, setProgress] = useState(0);
  const controller = useRef<AbortController | null>(null);
  useEffect(() => () => controller.current?.abort(), []);
  const mutation = useMutation({
    mutationFn: async (file: File) => {
      controller.current?.abort();
      const upload = new AbortController();
      controller.current = upload;
      setProgress(0);
      const id = await uploadActivity(file, {
        userID,
        apiURL: API_URL,
        signal: upload.signal,
        onProgress: setProgress,
      });
      if (!upload.signal.aborted) onUploaded(id);
      return id;
    },
  });
  return {
    ...mutation,
    progress,
    cancel: () => controller.current?.abort(),
  };
}
