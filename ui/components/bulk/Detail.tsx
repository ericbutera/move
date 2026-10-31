"use client";
import Link from "next/link";
import { useJob } from "@/lib/bulk/useJob";
import Results from "./Results";
import Summary from "./Summary";

export default function Detail({ owner, id }: { owner: string; id: string }) {
  const state = useJob(owner, id);
  return (
    <div className="space-y-6">
      <Link href="/bulk-imports" className="link">
        Bulk imports
      </Link>
      {state.job.isPending && <p role="status">Loading import…</p>}
      {state.job.error && <p role="alert">{state.job.error.message}</p>}
      {state.job.data && (
        <Summary
          job={state.job.data}
          action={state.action}
          waiting={state.waiting}
        />
      )}
      {state.results.error && <p role="alert">{state.results.error.message}</p>}
      {state.results.data && (
        <Results
          results={state.results.data}
          page={state.page}
          setPage={state.setPage}
        />
      )}
    </div>
  );
}
