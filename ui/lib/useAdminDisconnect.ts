"use client";

import toast from "react-hot-toast";
import { useApi } from "./useApi";
import { useInvalidateAdmin } from "./useInvalidateAdmin";

export function useAdminDisconnect(userID: string) {
  const api = useApi();
  const invalidate = useInvalidateAdmin();
  const mutation = api.useMutation(
    "delete",
    "/admin/integrations/strava/users/{id}",
  );
  return async () => {
    await mutation.mutateAsync({ params: { path: { id: userID } } });
    await invalidate();
    toast.success("Strava disconnected.");
  };
}
