import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import Pagination from "../ui/Pagination";
import type { useSegments } from "@/lib/useSegments";
import SegmentFilters from "./SegmentFilters";
import SegmentTable from "./SegmentTable";
import SegmentListNotice from "./SegmentListNotice";

type Props = { list: ReturnType<typeof useSegments> };

export default function SavedSegments({ list }: Props) {
  const segments = list.query.data?.segments ?? [];
  return (
    <AppCard
      as="section"
      aria-label="Saved segments"
      className="min-w-0"
      bodyClassName="min-w-0"
    >
      <CardHeader
        className="mb-4"
        title="Segments"
        actions={
          list.query.isFetching && (
            <span
              className="loading loading-spinner loading-xs"
              aria-label="Loading segments"
            />
          )
        }
      />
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
      {!list.query.isPending && !list.query.isError && segments.length > 0 && (
        <SegmentTable segments={segments} onDeleted={list.reset} />
      )}
      <Pagination {...list.pagination} />
    </AppCard>
  );
}
