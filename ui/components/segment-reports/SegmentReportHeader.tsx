import { SEGMENT_REPORTS, type SegmentReportKind } from "@/lib/segmentReports";
import CardHeader from "../ui/CardHeader";
import InfoTooltip from "../ui/InfoTooltip";
export default function SegmentReportHeader({
  kind,
}: {
  kind: SegmentReportKind;
}) {
  const report = SEGMENT_REPORTS[kind];
  return (
    <CardHeader
      title={report.title}
      titleExtras={
        <InfoTooltip
          label={"Segment " + kind + " details"}
          tip={report.help}
          icon={kind === "progress" ? "help" : "info"}
        />
      }
    />
  );
}
