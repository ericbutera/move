"use client";

import toast from "react-hot-toast";
import { useApi } from "./useApi";
import { useInvalidateAdmin } from "./useInvalidateAdmin";

export function useAdminReceiptRerun(id: string) {
  const api = useApi();
  const invalidate = useInvalidateAdmin();
  const input = { params: { path: { id } } };
  const query = api.useQuery("get", "/admin/integrations/receipts/{id}", input);
  const mutation = api.useMutation(
    "post",
    "/admin/integrations/receipts/{id}/rerun",
  );
  async function execute() {
    if (!query.data?.can_rerun)
      throw new Error(
        "This import is unavailable to rerun. Refresh its status.",
      );
    await mutation.mutateAsync({
      ...input,
      body: { run_id: query.data.run_id },
    });
    await query.refetch();
    await invalidate();
    toast.success("Import rerun queued.");
  }
  return { query, execute };
}
