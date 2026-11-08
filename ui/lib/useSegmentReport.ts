"use client";
import { useEffect } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { useSegmentChoices } from "./useSegmentChoices";
import { useSegment } from "./useSegment";
import { segmentReportHref, type SegmentReportKind } from "./segmentReports";
export function useSegmentReport(kind: SegmentReportKind) {
  const list = useSegmentChoices();
  const params = useSearchParams(),
    router = useRouter();
  const requested = params.get("segment_id");
  const initial = list.segments.find(
    (segment) => (segment.statistics?.timed_effort_count ?? 0) > 0,
  );
  const id = requested || (!list.query.hasNextPage && initial?.id) || "";
  const query = useSegment(id);
  useEffect(() => {
    if (!requested && id)
      router.replace(segmentReportHref(kind, id), { scroll: false });
  }, [requested, id, kind, router]);
  function select(value: string) {
    router.replace(segmentReportHref(kind, value), { scroll: false });
  }
  return { list, id, query, select };
}
