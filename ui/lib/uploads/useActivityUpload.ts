"use client";

import type { ImportCommand } from "../activities/types";
import { useEffect, useRef } from "react";
import { activityUploadOptions } from "./activityUpload";
import { validateActivity } from "./validation";
import { useApi } from "../useApi";

export function useActivityUpload(
  onUploaded: (command: ImportCommand) => void,
) {
  const $api = useApi();
  const controller = useRef<AbortController | null>(null);
  useEffect(() => () => controller.current?.abort(), []);
  const mutation = $api.useMutation("post", "/uploads/activities", {
    onMutate: ({ body }) => validateActivity(body as unknown as File),
    onSuccess: (command, variables) => {
      if (!variables.signal?.aborted) onUploaded(command);
    },
  });
  return {
    ...mutation,
    mutate: (file: File) => {
      controller.current?.abort();
      const upload = new AbortController();
      controller.current = upload;
      mutation.mutate(activityUploadOptions(file, upload.signal));
    },
    cancel: () => controller.current?.abort(),
  };
}
