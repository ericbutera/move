"use client";

import Link from "next/link";
import { useUploadHistoryDetail } from "@/lib/uploads/useUploadHistoryDetail";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import RetryNotice from "../ui/RetryNotice";
import Outcome from "./Outcome";

export default function Detail({ userID, id }: { userID: string; id: string }) {
  const { query, action } = useUploadHistoryDetail(userID, id);
  if (query.isPending) return <p>Loading upload…</p>;
  if (query.isError)
    return (
      <RetryNotice onRetry={() => void query.refetch()}>
        Could not load upload.
      </RetryNotice>
    );
  const upload = query.data;
  return (
    <AppCard>
      <CardHeader title={upload.filename} />
      <Outcome
        result={upload}
        onRetry={() => action.mutate()}
        retrying={action.isPending}
      />
      {upload.error && <p className="text-error">{upload.error}</p>}
      {action.error && <p role="alert">{action.error.message}</p>}
      {upload.activity_id && (
        <Link
          href={"/activities#activity-" + upload.activity_id}
          className="link"
        >
          View activity
        </Link>
      )}
      <Link href="/upload" className="btn btn-primary mt-4">
        Upload another file
      </Link>
      <Link href="/uploads" className="link">
        View upload history
      </Link>
    </AppCard>
  );
}
