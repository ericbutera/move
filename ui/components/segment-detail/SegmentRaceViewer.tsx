"use client";
import Link from "next/link";
import { useSegmentComparison } from "@/lib/useSegmentComparison";
import RacePlaybackWorkspace from "./RacePlaybackWorkspace";
export default function SegmentRaceViewer({ id }: { id: string }) {
  const workspace = useSegmentComparison(id);
  if (!workspace.loading && !workspace.error)
    return <RacePlaybackWorkspace id={id} workspace={workspace} />;
  return (
    <section className="grid min-h-dvh place-items-center bg-base-200 p-6">
      <div className="card max-w-xl bg-base-100 shadow-xl">
        <div className="card-body">
          {workspace.loading && <p role="status">Loading race…</p>}
          {workspace.error && (
            <p role="alert">Race data could not be loaded.</p>
          )}
          <Link className="btn btn-sm" href={"/segments/" + id}>
            Back to segment
          </Link>
        </div>
      </div>
    </section>
  );
}
