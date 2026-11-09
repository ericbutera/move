import type { useSegmentReport } from "@/lib/useSegmentReport";
import type { SegmentReportKind } from "@/lib/segmentReports";
import SegmentAnalysisReport from "./SegmentAnalysisReport";
import SegmentProgressReport from "./SegmentProgressReport";
export default function SegmentReportResults({
  state,
  kind,
}: {
  state: ReturnType<typeof useSegmentReport>;
  kind: SegmentReportKind;
}) {
  return kind === "analysis" ? (
    <SegmentAnalysisReport state={state} />
  ) : (
    <SegmentProgressReport state={state} />
  );
}
