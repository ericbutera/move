"use client";

import { useEffect, useRef, useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { uploadRecording } from "./recordingUpload";
import { useConfig } from "../config-context";

export function useRecordingUpload(
  userID: string,
  onUploaded: (id: string) => void,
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
      const id = await uploadRecording(file, {
        userID,
        apiURL: API_URL,
        signal: upload.signal,
        onProgress: setProgress,
      });
      if (!upload.signal.aborted) onUploaded(id);
      return id;
    },
  });
  return { ...mutation, progress, pause: () => controller.current?.abort() };
}
