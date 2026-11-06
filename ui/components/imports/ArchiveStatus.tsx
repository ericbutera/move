"use client";

import Link from "next/link";
import ArchiveSummary from "./ArchiveSummary";
import ArchiveRecoveryGuidance from "./ArchiveRecoveryGuidance";
import { useArchiveImport } from "@/lib/useArchiveImport";

const messages = {
  running: "Importing your history. You can leave this page while it runs.",
  completed: "History import complete.",
  partial: "History imported with a few files that could not be read.",
  failed:
    "History import failed. Any successfully saved activities remain available.",
  cancelled:
    "History import stopped. Successfully saved activities remain available.",
  retained: "Your ZIP is retained. Rerun it whenever you are ready.",
};

export default function ArchiveStatus({ id }: { id: string }) {
  const { query, retry, retrying } = useArchiveImport(id);
  if (query.isPending) return <p role="status">Loading import…</p>;
  if (query.isError)
    return <p role="alert">This import could not be loaded.</p>;
  const result = query.data;
  const canRetry = result.status !== "running";
  return (
    <div className="flex flex-col gap-4">
      <h1 className="text-3xl font-semibold">{result.filename}</h1>
      <p role="status">{messages[result.status]}</p>
      {result.message && <p>{result.message}</p>}
      <button
        type="button"
        className="btn btn-sm btn-ghost self-start"
        disabled={query.isFetching}
        onClick={() => void query.refetch()}
      >
        Refresh status
      </button>
      <ArchiveSummary summary={result.summary} />
      <ArchiveRecoveryGuidance status={result.status} />
      {canRetry && (
        <button className="btn self-start" disabled={retrying} onClick={retry}>
          {retrying ? "Starting…" : "Rerun retained ZIP"}
        </button>
      )}
      <Link className="link" href="/activities">
        Your activities
      </Link>
    </div>
  );
}
