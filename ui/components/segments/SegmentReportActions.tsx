"use client";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import {
  SEGMENT_REPORTS,
  segmentReportHref,
  type SegmentReportKind,
} from "@/lib/segmentReports";
export default function SegmentReportActions({ id }: { id: string }) {
  const efforts = useSearchParams().get("efforts");
  return (
    <>
      {(Object.keys(SEGMENT_REPORTS) as SegmentReportKind[]).map((kind) => (
        <li key={kind}>
          <Link href={segmentReportHref(kind, id, efforts)}>
            {SEGMENT_REPORTS[kind].title}
          </Link>
        </li>
      ))}
    </>
  );
}
