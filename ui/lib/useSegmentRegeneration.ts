"use client";

import { useApi } from "./useApi";

export function useSegmentRegeneration(owner: string) {
  const api = useApi();
  const mutation = api.useMutation(
    "post",
    "/admin/users/{id}/segments/regenerate",
  );
  return {
    mutation,
    queue: (ids: string[]) =>
      mutation.mutate({
        params: { path: { id: owner } },
        body: { ids },
      }),
  };
}
