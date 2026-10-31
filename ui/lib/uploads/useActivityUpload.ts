"use client";

import type { ImportCommand } from "../activities/types";
import { useEffect, useRef } from "react";
import { useMutation } from "@tanstack/react-query";
import { uploadActivity } from "./activityUpload";
import { useConfig } from "../config-context";

export function useActivityUpload(
  onUploaded: (command: ImportCommand) => void,
) {
  const { API_URL } = useConfig();
  const controller = useRef<AbortController | null>(null);
  useEffect(() => () => controller.current?.abort(), []);
  const mutation = useMutation({
    mutationFn: async (file: File) => {
      controller.current?.abort();
      const upload = new AbortController();
      controller.current = upload;
      const command = await uploadActivity(file, API_URL, upload.signal);
      if (!upload.signal.aborted) onUploaded(command);
      return command;
    },
  });
  return {
    ...mutation,
    cancel: () => controller.current?.abort(),
  };
}
