"use client";
import { useSegmentEfforts } from "@/lib/useSegmentEfforts";
import { useEffortSelection } from "@/lib/useEffortSelection";
import Pagination from "../ui/Pagination";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import SegmentEffortFilters from "./SegmentEffortFilters";
import SegmentOverallTable from "./SegmentOverallTable";
import SegmentEffortsTable from "./SegmentEffortsTable";
import QueryFeedback from "../ui/QueryFeedback";
export default function SegmentDetailEffortsSection({ id }: { id: string }) {
  const { query, page, ...filters } = useSegmentEfforts(id),
    selection = useEffortSelection(id);
  const { sort, navigate } = filters;
  return (
    <AppCard as="section" aria-label="Segment efforts" bodyClassName="gap-3">
      <CardHeader title="Efforts" />
      <SegmentEffortFilters {...filters} />
      <QueryFeedback
        query={query}
        pendingLabel="Loading attempts…"
        errorLabel="Attempts could not be loaded."
      />
      {query.data && (
        <>
          <p className="text-sm text-base-content/70">
            {sort === "overall"
              ? `${query.data.total} riders · All-time global top ten`
              : `${query.data.total} efforts · Select up to eight to compare`}
          </p>
          {sort === "overall" ? (
            <SegmentOverallTable efforts={query.data.efforts} />
          ) : (
            <SegmentEffortsTable
              efforts={query.data.efforts}
              selection={selection}
            />
          )}
          {query.data.total === 0 && <p>No attempts match these filters.</p>}
          <Pagination
            page={page}
            perPage={25}
            total={query.data.total}
            onPageChange={(next) => navigate({ page: String(next) })}
          />
        </>
      )}
    </AppCard>
  );
}
