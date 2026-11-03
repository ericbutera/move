"use client";

import AppCard from "../ui/AppCard";
import Pagination from "../ui/Pagination";
import { useSegments } from "@/lib/useSegments";
import SegmentUpload from "./SegmentUpload";
import SegmentFilters from "./SegmentFilters";
import SegmentTable from "./SegmentTable";
import SegmentListNotice from "./SegmentListNotice";

export default function Segments() {
  const list = useSegments();
  const segments = list.query.data?.segments ?? [];
  return (
    <>
      <h1 className="text-3xl font-semibold">Segments</h1>
      <SegmentUpload onUploaded={list.reset} />
      <AppCard as="section" aria-label="Saved segments" className="min-w-0">
        <h2 className="text-xl font-semibold">Saved segments</h2>
        <SegmentFilters
          search={list.search}
          mode={list.mode}
          filter={list.filter}
        />
        <SegmentListNotice
          pending={list.query.isPending}
          error={list.query.isError}
          empty={segments.length === 0}
          filtered={!!list.search || !!list.mode}
          onRetry={() => void list.query.refetch()}
        />
        {!list.query.isPending &&
          !list.query.isError &&
          segments.length > 0 && (
            <SegmentTable segments={segments} onDeleted={list.reset} />
          )}
        <Pagination {...list.pagination} />
      </AppCard>
    </>
  );
}
