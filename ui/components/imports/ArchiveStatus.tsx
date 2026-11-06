"use client";

import Link from "next/link";
import QueryFeedback from "../ui/QueryFeedback";
import { isTransientApiError } from "@/lib/apiErrors";
import RefreshButton from "../ui/RefreshButton";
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
  const { query, refresh, retry, retrying } = useArchiveImport(id);
  const feedback = (
    <QueryFeedback
      query={{ ...query, refetch: refresh }}
      pendingLabel="Loading import…"
      errorLabel="Import status could not be refreshed."
    />
  );
  if (!query.data || (query.isError && !isTransientApiError(query.error)))
    return feedback;
  const result = query.data;
  const canRetry = result.status !== "running";
  return (
    <div className="flex flex-col gap-4">
      {feedback}
      <h1 className="text-3xl font-semibold">{result.filename}</h1>
      <p role="status">{messages[result.status]}</p>
      {result.message && <p>{result.message}</p>}
      <RefreshButton
        label="Refresh status"
        loading={query.isFetching}
        onRefresh={() => void refresh()}
      />
      <ArchiveSummary
        summary={result.summary}
        running={result.status === "running"}
      />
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
