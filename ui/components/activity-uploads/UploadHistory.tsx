"use client";

import AppCard from "../ui/AppCard";
import Pagination from "../ui/Pagination";
import UploadHistoryNotice from "./UploadHistoryNotice";
import UploadHistoryHeader from "./UploadHistoryHeader";
import UploadHistoryTable from "./UploadHistoryTable";
import { useUploadHistory } from "@/lib/useUploadHistory";
import { uploadActive } from "@/lib/uploadPresentation";

export default function UploadHistory() {
  const { query, uploads, pagination } = useUploadHistory();
  return (
    <AppCard
      as="section"
      aria-label="Upload queue"
      className="min-w-0"
      bodyClassName="min-w-0"
    >
      <UploadHistoryHeader
        active={uploads.filter(uploadActive).length}
        loading={query.isFetching}
        onRefresh={() => void query.refetch()}
      />
      <UploadHistoryNotice
        loading={query.isPending}
        error={query.isError}
        empty={uploads.length === 0}
        onRetry={() => void query.refetch()}
      />
      <UploadHistoryTable uploads={uploads} />
      <Pagination {...pagination} />
    </AppCard>
  );
}
