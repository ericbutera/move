"use client";
import Link from "next/link";
import { useHistory } from "@/lib/bulk/useHistory";
import Paging from "./Paging";

export default function History({ owner }: { owner: string }) {
  const { query, page, setPage } = useHistory(owner);
  return (
    <section className="space-y-4" aria-label="Bulk import history">
      <h2 className="text-xl font-semibold">Previous imports</h2>
      {query.isPending && <p role="status">Loading imports…</p>}
      {query.error && <p role="alert">{query.error.message}</p>}
      {query.data && (
        <>
          <ul className="space-y-2">
            {(query.data.data ?? []).map((job) => (
              <li key={job.id}>
                <Link className="link" href={`/bulk-imports/${job.id}`}>
                  {job.filename}
                </Link>
                {" · "}
                {job.provider}
                {" · "}
                {job.status}
                {" · "}
                {job.processed}/{job.total} activities
              </li>
            ))}
          </ul>
          {!query.data.data?.length && <p>No bulk imports yet.</p>}
          <Paging
            page={page}
            total={query.data.metadata.total_pages}
            setPage={setPage}
          />
        </>
      )}
    </section>
  );
}
