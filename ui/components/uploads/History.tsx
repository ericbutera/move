"use client";

import Link from "next/link";
import { useUploadHistory } from "@/lib/uploads/useUploadHistory";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import PageControls from "../ui/PageControls";
import RetryNotice from "../ui/RetryNotice";
import Entry from "./Entry";

export default function History({ userID }: { userID: string }) {
  const { page, setPage, query } = useUploadHistory(userID);
  if (query.isPending) return <p>Loading uploads…</p>;
  if (query.isError)
    return (
      <RetryNotice onRetry={() => void query.refetch()}>
        Could not load uploads.
      </RetryNotice>
    );
  return (
    <AppCard>
      <CardHeader
        title="Uploads"
        description="Single activity files and their results."
      />
      <Link href="/upload" className="btn btn-primary mt-4">
        Upload activity
      </Link>
      {query.data.metadata.total === 0 && <p>No uploads yet.</p>}
      <ul>
        {query.data.data.map((upload) => (
          <Entry key={upload.id} upload={upload} />
        ))}
      </ul>
      <PageControls
        page={page}
        total={query.data.metadata.total_pages}
        onPage={setPage}
      />
    </AppCard>
  );
}
