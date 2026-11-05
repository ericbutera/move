"use client";
import { useSegmentEfforts } from "@/lib/useSegmentEfforts";
import { useEffortSelection } from "@/lib/useEffortSelection";
import Pagination from "../ui/Pagination";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import SegmentEffortFilters from "./SegmentEffortFilters";
import SegmentEffortsTable from "./SegmentEffortsTable";
export default function SegmentDetailEffortsSection({ id }: { id: string }) {
  const { query, page, sort, navigate } = useSegmentEfforts(id),
    selection = useEffortSelection(id);
  return (
    <AppCard as="section" aria-label="Segment efforts" bodyClassName="gap-3">
      <CardHeader title="Efforts" />
      <SegmentEffortFilters sort={sort} navigate={navigate} />
      {query.isPending && <p role="status">Loading attempts…</p>}
      {query.isError && (
        <p role="alert">
          Attempts could not be loaded.{" "}
          <button className="btn btn-sm" onClick={() => void query.refetch()}>
            Retry
          </button>
        </p>
      )}
      {query.data && (
        <>
          <p className="text-sm text-base-content/70">
            {query.data.total} efforts · Select up to eight to compare
          </p>
          <SegmentEffortsTable
            efforts={query.data.efforts}
            selection={selection}
          />
          {query.data.total === 0 && <p>No attempts match these filters.</p>}
          <Pagination
            page={page}
            perPage={25}
            total={query.data.total}
            onPageChange={(next) => navigate("page", String(next))}
          />
        </>
      )}
    </AppCard>
  );
}
