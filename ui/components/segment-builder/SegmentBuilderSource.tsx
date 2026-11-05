"use client";
import { useSegmentBuilder } from "@/lib/useSegmentBuilder";
import AppCard from "../ui/AppCard";
import SegmentBuilderSourceResult from "./SegmentBuilderSourceResult";
export default function SegmentBuilderSource({ id }: { id: string }) {
  const { query, setPage } = useSegmentBuilder(id);
  const reload = () => {
    void query.refetch();
  };
  if (query.isPending) return <p role="status">Loading activity route…</p>;
  if (query.isError)
    return (
      <AppCard>
        <p role="alert">Activity route could not be loaded.</p>
        <button className="btn btn-sm self-start" onClick={reload}>
          Reload route
        </button>
      </AppCard>
    );
  return (
    <SegmentBuilderSourceResult
      source={query.data}
      reload={reload}
      changePage={setPage}
    />
  );
}
