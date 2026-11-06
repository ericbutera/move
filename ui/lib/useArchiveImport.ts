"use client";

import toast from "react-hot-toast";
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
      staleTime: 0,
      refetchOnWindowFocus: true,
    },
  );
  const retry = api.useMutation("post", "/uploads/archives/{id}/retry", {
    onSuccess: (result) => {
      toast.success("History import queued.");
      router.replace(`/imports/${result.id}`);
      void query.refetch();
    },
  });
  async function refresh() {
    const response = await query.refetch();
    if (!response.isError) toast.success("Import status refreshed.");
  }
  return {
    query,
    refresh,
    retry: () => retry.mutate({ params: { path: { id } } }),
    retrying: retry.isPending,
  };
}
