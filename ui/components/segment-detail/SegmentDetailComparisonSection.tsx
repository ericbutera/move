"use client";
import Link from "next/link";
import AppCard from "../ui/AppCard";
import { useApi } from "@/lib/useApi";
import { useEffortSelection } from "@/lib/useEffortSelection";
import SegmentComparisonWorkspace from "./SegmentComparisonWorkspace";
export default function SegmentDetailComparisonSection({ id }: { id: string }) {
  const { selected } = useEffortSelection();
  const efforts = selected.join(",");
  const query = useApi().useQuery(
    "get",
    "/segments/{id}/comparison",
    { params: { path: { id }, query: { efforts } } },
    { enabled: selected.length > 0 },
  );
  return (
    <AppCard as="section" aria-label="Comparison workspace">
      <div className="mb-4 flex items-center justify-between">
        <h2 className="text-xl font-semibold">Compare attempts</h2>
        {selected.length > 0 && (
          <Link
            className="btn btn-primary btn-sm"
            href={`/segments/${id}/race?efforts=${efforts}`}
          >
            Race viewer
          </Link>
        )}
      </div>
      {selected.length === 0 && (
        <p>
          Select attempts above to compare their saved progress and signals.
        </p>
      )}
      {query.isFetching && <p role="status">Loading selected attempts…</p>}
      {query.isError && (
        <p role="alert">
          Comparison unavailable. Try rebuilding activity analysis.
        </p>
      )}
      {query.data && (
        <SegmentComparisonWorkspace efforts={query.data.efforts} />
      )}
    </AppCard>
  );
}
