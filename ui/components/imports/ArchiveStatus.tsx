"use client";

import Link from "next/link";
import ArchiveSummary from "./ArchiveSummary";
import { useArchiveImport } from "@/lib/useArchiveImport";

const messages = {
  running: "Importing your history. You can leave this page while it runs.",
  completed: "History import complete.",
  partial: "History imported with a few files that could not be read.",
  failed:
    "History import failed. Any successfully saved activities remain available.",
  cancelled:
    "History import stopped. Successfully saved activities remain available.",
  retained: "Your ZIP is retained. Start an import to process it again.",
};

export default function ArchiveStatus({ id }: { id: string }) {
  const { query, retry, retrying } = useArchiveImport(id);
  if (query.isPending) return <p role="status">Loading import…</p>;
  if (query.isError)
    return <p role="alert">This import could not be loaded.</p>;
  const result = query.data;
  const canRetry = ["failed", "cancelled", "retained"].includes(result.status);
  return (
    <div className="flex flex-col gap-4">
      <h1 className="text-3xl font-semibold">{result.filename}</h1>
      <p role="status">{messages[result.status]}</p>
      {result.message && <p>{result.message}</p>}
      <ArchiveSummary summary={result.summary} />
      {canRetry && (
        <button className="btn self-start" disabled={retrying} onClick={retry}>
          {retrying ? "Starting…" : "Retry retained ZIP"}
        </button>
      )}
      <Link className="link" href="/activities">
        Your activities
      </Link>
    </div>
  );
}
