"use client";
import { useEffect } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { useSegmentChoices } from "./useSegmentChoices";
import { useSegment } from "./useSegment";
import {
  segmentReportSelectionHref,
  type SegmentReportKind,
} from "./segmentReports";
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
      router.replace(segmentReportSelectionHref(kind, id, params), {
        scroll: false,
      });
  }, [requested, id, kind, router, params]);
  function select(value: string) {
    router.replace(segmentReportSelectionHref(kind, value, params), {
      scroll: false,
    });
  }
  return { list, id, query, select };
}
