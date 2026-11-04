"use client";
import Link from "next/link";
import { useEffortSelection } from "@/lib/useEffortSelection";
import { useApi } from "@/lib/useApi";
import RacePlaybackWorkspace from "./RacePlaybackWorkspace";
export default function SegmentRaceViewer({ id }: { id: string }) {
  const { selected } = useEffortSelection();
  const efforts = selected.join(",");
  const query = useApi().useQuery(
    "get",
    "/segments/{id}/comparison",
    { params: { path: { id }, query: { efforts } } },
    { enabled: selected.length > 0 },
  );
  return (
    <section className="space-y-5">
      <Link className="link" href={`/segments/${id}?efforts=${efforts}`}>
        ← Segment comparison
      </Link>
      <h1 className="text-3xl font-semibold">Race viewer</h1>
      {selected.length === 0 && (
        <p>Select timed attempts from the segment to start a race.</p>
      )}
      {query.isFetching && <p role="status">Loading race…</p>}
      {query.isError && <p role="alert">Race data unavailable.</p>}
      {query.data && (
        <RacePlaybackWorkspace key={efforts} efforts={query.data.efforts} />
      )}
    </section>
  );
}
