"use client";

import { useAdminReceiptRerun } from "@/lib/useAdminReceiptRerun";
import AdminConfirm from "./AdminConfirm";

type Props = { id: string; onClose: () => void };

export default function AdminReceiptRerun({ id, onClose }: Props) {
  const { query, execute } = useAdminReceiptRerun(id);
  let description = "Checking this import's processing status…";
  if (query.data) {
    description = query.data.can_rerun
      ? "Retry this failed import using its original delivery and retained activity data."
      : `This import is ${query.data.status.replaceAll("_", " ")}. Only failed or timed-out imports can be rerun.`;
  }
  return (
    <AdminConfirm
      title="Rerun import"
      description={description}
      disabled={!query.data?.can_rerun || query.isFetching || !!query.error}
      error={query.error}
      onConfirm={execute}
      onClose={onClose}
    />
  );
}
