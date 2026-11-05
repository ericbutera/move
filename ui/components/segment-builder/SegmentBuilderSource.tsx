"use client";
import { useSegmentBuilder } from "@/lib/useSegmentBuilder";
import ApiErrorMessage from "../ui/ApiErrorMessage";
import AppCard from "../ui/AppCard";
import SegmentBuilderSourceResult from "./SegmentBuilderSourceResult";
export default function SegmentBuilderSource({
  id,
  editing = false,
}: {
  id: string;
  editing?: boolean;
}) {
  const { query, setPage } = useSegmentBuilder(id, editing);
  const reload = () => {
    void query.refetch();
  };
  if (query.isPending) return <p role="status">Loading activity route…</p>;
  if (query.isError)
    return (
      <AppCard>
        <p role="alert">
          <ApiErrorMessage error={query.error} />
        </p>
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
