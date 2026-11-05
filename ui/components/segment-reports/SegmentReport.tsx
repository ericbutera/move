"use client";
import { useSegmentReport } from "@/lib/useSegmentReport";
import type { SegmentReportKind } from "@/lib/segmentReports";
import AppCard from "../ui/AppCard";
import SegmentReportHeader from "./SegmentReportHeader";
import SegmentReportPicker from "./SegmentReportPicker";
import SegmentReportResults from "./SegmentReportResults";
export default function SegmentReport({ kind }: { kind: SegmentReportKind }) {
  const state = useSegmentReport(kind);
  return (
    <AppCard as="section" bodyClassName="gap-5">
      <SegmentReportHeader kind={kind} />
      <SegmentReportPicker state={state} />
      <SegmentReportResults state={state} kind={kind} />
    </AppCard>
  );
}
