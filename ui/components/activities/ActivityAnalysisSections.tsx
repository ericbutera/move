"use client";
import ActivityAnalysisCards from "./ActivityAnalysisCards";
import ActivityAnalysisError from "./ActivityAnalysisError";
import QueryFeedback from "../ui/QueryFeedback";
import { useActivityAnalysis } from "@/lib/useActivityAnalysis";
import { isTransientApiError } from "@/lib/apiErrors";
export default function ActivityAnalysisSections({ id }: { id: string }) {
  const { query, retry, pages, paginate } = useActivityAnalysis(id);
  if (query.isPending) return <p role="status">Loading activity details…</p>;
  if (!query.data || (query.isError && !isTransientApiError(query.error)))
    return <ActivityAnalysisError onRetry={retry} />;
  return (
    <>
      <QueryFeedback
        query={{ ...query, refetch: retry }}
        pendingLabel="Loading activity details…"
        errorLabel="Could not refresh activity details. Showing last loaded results."
      />
      <ActivityAnalysisCards
        id={id}
        data={query.data}
        pages={pages}
        paginate={paginate}
      />
    </>
  );
}
