"use client";

import Link from "next/link";
import ActivityFacts from "./ActivityFacts";
import { useApi } from "@/lib/useApi";

export default function ActivityDetail({ id }: { id: string }) {
  const api = useApi();
  const query = api.useQuery("get", "/activities/{id}", {
    params: { path: { id } },
  });
  if (query.isPending) return <p role="status">Loading activity…</p>;
  if (query.isError) return <p role="alert">Activity unavailable.</p>;
  return (
    <>
      <Link className="link" href="/activities">
        Your activities
      </Link>
      <h1 className="text-3xl font-semibold">{query.data.title}</h1>
      <ActivityFacts activity={query.data} />
    </>
  );
}
