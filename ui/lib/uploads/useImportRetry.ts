"use client";

import { useRouter } from "next/navigation";
import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "../useApi";

export function useImportRetry(fileID: string | undefined) {
  const router = useRouter();
  const client = useQueryClient();
  const $api = useApi();
  const action = $api.useMutation("post", "/activities/import", {
    onMutate: ({ body }) => {
      if (!body.file_id)
        throw new Error("Upload the original activity file to try again.");
    },
    onSuccess: (command) => {
      void client.invalidateQueries(
        $api.queryOptions("get", "/activities/import"),
      );
      router.push(`/uploads/${command.id}`);
    },
  });
  return {
    ...action,
    mutate: () => action.mutate({ body: { file_id: fileID ?? "" } }),
  };
}
