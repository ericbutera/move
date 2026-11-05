"use client";
import { useSegments } from "@/lib/useSegments";
import SegmentUpload from "./SegmentUpload";
import SavedSegments from "./SavedSegments";

export default function Segments() {
  const list = useSegments();
  return (
    <section className="grid min-w-0 grid-cols-1 gap-6" aria-label="Segments">
      <h1 className="sr-only">Segments</h1>
      <SegmentUpload onUploaded={list.reset} />
      <SavedSegments list={list} />
    </section>
  );
}
