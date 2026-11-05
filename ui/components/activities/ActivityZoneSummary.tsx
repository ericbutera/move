import { formatDateTime } from "@/lib/dateFormatting";
import Link from "next/link";
import { formatDuration } from "@/lib/activityFormatting";
import type { ActivityAnalysis } from "@/lib/activityAnalysis";

export default function ActivityZoneSummary({
  summary,
}: {
  summary?: ActivityAnalysis["heart_rate_zone_summary"];
}) {
  if (!summary) return null;
  if (!summary.ceilings_bpm.length)
    return (
      <p className="text-sm">
        No thresholds apply to this activity.{" "}
        <Link className="link" href="/account">
          Configure heart-rate zones
        </Link>
        , then rebuild this activity&apos;s analysis.
      </p>
    );
  return (
    <p className="text-sm text-base-content/70">
      Settings from {formatDateTime(summary.effective_date)}:{" "}
      {summary.ceilings_bpm.join(" / ")} bpm. Shares use{" "}
      {formatDuration(summary.classified_seconds)} of measured sensor intervals;{" "}
      {formatDuration(summary.unclassified_seconds)} is unclassified. Missing
      readings, source breaks and gaps of two minutes or more are excluded. This
      is observed sensor time, not moving or timer time.
    </p>
  );
}
