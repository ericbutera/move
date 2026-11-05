import ActivitySegmentRow from "./ActivitySegmentRow";
import type { SegmentEffort } from "@/lib/activityAnalysis";
import ActivityEmptyState from "./ActivityEmptyState";

export default function ActivitySegmentsTable({
  efforts,
}: {
  efforts: SegmentEffort[];
}) {
  if (efforts.length === 0)
    return (
      <ActivityEmptyState>
        No matched segments are available for this activity.
      </ActivityEmptyState>
    );
  return (
    <section aria-label="Matched segments">
      <ul className="list overflow-hidden bg-base-100">
        {efforts.map((effort) => (
          <ActivitySegmentRow key={effort.id} effort={effort} />
        ))}
      </ul>
    </section>
  );
}
