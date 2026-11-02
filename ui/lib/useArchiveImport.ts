"use client";

import { useRouter } from "next/navigation";
import { useApi } from "./useApi";

export function useArchiveImport(id: string) {
  const api = useApi();
  const router = useRouter();
  const query = api.useQuery(
    "get",
    "/uploads/archives/{id}",
    {
      params: { path: { id } },
    },
    {
      refetchInterval: (current) =>
        current.state.data?.status === "running" ? 2000 : false,
    },
  );
  const retry = api.useMutation("post", "/uploads/archives/{id}/retry", {
    onSuccess: (result) => {
      router.replace(`/imports/${result.id}`);
      void query.refetch();
    },
  });
  return {
    query,
    retry: () => retry.mutate({ params: { path: { id } } }),
    retrying: retry.isPending,
  };
}
