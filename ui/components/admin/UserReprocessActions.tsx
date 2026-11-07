import type { useUserReprocess } from "@/lib/useUserReprocess";
import ApiErrorMessage from "../ui/ApiErrorMessage";
import RefreshButton from "../ui/RefreshButton";

type Props = { controller: ReturnType<typeof useUserReprocess> };
export default function UserReprocessActions({ controller }: Props) {
  const { query, reprocess, start } = controller;
  return (
    <>
      <div className="flex flex-wrap gap-2">
        <button
          className="btn btn-primary"
          type="button"
          onClick={start}
          disabled={
            !query.isSuccess ||
            query.data?.status === "running" ||
            reprocess.isPending
          }
        >
          {reprocess.isPending ? "Queuing…" : "Reprocess all activities"}
        </button>
        <RefreshButton
          loading={query.isFetching}
          onRefresh={() => void query.refetch()}
        />
      </div>
      {query.isPending && <p role="status">Loading account reprocessing…</p>}
      {query.error && <ApiErrorMessage error={query.error} />}
      {reprocess.error && <ApiErrorMessage error={reprocess.error} />}
    </>
  );
}
