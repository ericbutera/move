"use client";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import AppCard from "../ui/AppCard";
import SegmentBuilderSource from "./SegmentBuilderSource";
export default function SegmentBuilderPage() {
  const params = useSearchParams();
  const segmentId = params.get("segmentId");
  const id = segmentId ? null : params.get("activityId");
  return (
    <section className="space-y-6">
      <AppCard>
        <h1 className="text-4xl font-semibold tracking-tight">
          Segment builder
        </h1>
      </AppCard>
      {id ? (
        <SegmentBuilderSource key={id} id={id} />
      ) : (
        <AppCard>
          <p>
            {segmentId
              ? "Uploaded segments cannot be edited. Create a new segment from an activity."
              : "Open an activity and choose Create segment from its actions menu."}
          </p>
          <Link className="btn btn-primary self-start" href="/activities">
            Choose an activity
          </Link>
        </AppCard>
      )}
    </section>
  );
}
