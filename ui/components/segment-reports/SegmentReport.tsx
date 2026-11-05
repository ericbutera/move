"use client";
import { useSegmentReport } from "@/lib/useSegmentReport";
import { SEGMENT_REPORTS, type SegmentReportKind } from "@/lib/segmentReports";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import SegmentReportPicker from "./SegmentReportPicker";
import SegmentReportResults from "./SegmentReportResults";
export default function SegmentReport({ kind }: { kind: SegmentReportKind }) {
  const state = useSegmentReport(kind);
  return (
    <AppCard as="section" bodyClassName="gap-5">
      <CardHeader>
        <h1 className="text-2xl font-semibold">
          {SEGMENT_REPORTS[kind].title}
        </h1>
      </CardHeader>
      <SegmentReportPicker state={state} />
      <SegmentReportResults state={state} kind={kind} />
    </AppCard>
  );
}
