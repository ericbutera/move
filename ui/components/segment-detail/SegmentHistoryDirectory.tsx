"use client";
import Link from "next/link";
import { useSegments } from "@/lib/useSegments";
import Pagination from "../ui/Pagination";
export default function SegmentHistoryDirectory({
  mode,
}: {
  mode: "fastest" | "awards";
}) {
  const list = useSegments();
  return (
    <section className="mx-auto max-w-6xl space-y-4 px-4 py-8">
      <h1 className="text-3xl font-semibold">
        {mode === "fastest" ? "Leaderboards" : "Personal achievements"}
      </h1>
      <p>
        Your saved segment results. Choose a segment to explore its history.
      </p>
      {list.query.isPending && <p role="status">Loading segments…</p>}
      {list.query.isError && <p role="alert">Segments could not be loaded.</p>}
      <ul className="menu rounded-box border border-base-300">
        {list.query.data?.segments.map((segment) => (
          <li key={segment.id}>
            <Link href={`/segments/${segment.id}?sort=${mode}`}>
              {segment.title}
            </Link>
          </li>
        ))}
      </ul>
      {list.query.data?.segments.length === 0 && (
        <p>
          <Link className="link" href="/segments">
            Import a segment
          </Link>{" "}
          to start matching your rides.
        </p>
      )}
      <Pagination {...list.pagination} />
    </section>
  );
}
