"use client";

import toast from "react-hot-toast";
import { useApi } from "./useApi";

export function useUserReprocess(userID: string) {
  const api = useApi();
  const params = { path: { user_id: userID } };
  const query = api.useQuery(
    "get",
    "/admin/users/{user_id}/activities/reprocess",
    { params },
    {
      staleTime: 0,
      refetchOnWindowFocus: true,
    },
  );
  const reprocess = api.useMutation(
    "post",
    "/admin/users/{user_id}/activities/reprocess",
    {
      onSuccess: () => {
        toast.success("Account activity reprocessing queued.");
        void query.refetch();
      },
    },
  );
  return { query, reprocess, start: () => reprocess.mutate({ params }) };
}
