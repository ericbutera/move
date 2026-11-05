"use client";
import { useSegmentYearly } from "@/lib/useSegmentYearly";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import Pagination from "../ui/Pagination";
import SegmentYearlyResults from "./SegmentYearlyResults";
export default function SegmentYearlyBests({ id }: { id: string }) {
  const { query, page, setPage } = useSegmentYearly(id);
  return (
    <AppCard as="section" aria-label="Yearly bests" bodyClassName="gap-4">
      <CardHeader
        title="Yearly bests"
        description="Your fastest timed attempt in each UTC year."
      />
      {query.isPending && <p role="status">Loading yearly bests…</p>}
      {query.isError && (
        <p role="alert">
          Yearly bests could not be loaded.{" "}
          <button className="btn btn-sm" onClick={() => void query.refetch()}>
            Retry
          </button>
        </p>
      )}
      {query.data && (
        <>
          <SegmentYearlyResults data={query.data} segmentID={id} />
          <Pagination
            page={page}
            perPage={query.data.per_page}
            total={query.data.total}
            onPageChange={setPage}
          />
        </>
      )}
    </AppCard>
  );
}
