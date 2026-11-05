import Link from "next/link";
import ActivityEffortSelection from "./ActivityEffortSelection";
import ActivityEffortFacts from "./ActivityEffortFacts";
import EffortAchievement from "../segments/EffortAchievement";
import type { SegmentEffort } from "@/lib/activityAnalysis";

export default function ActivitySegmentRow({
  effort,
}: {
  effort: SegmentEffort;
}) {
  return (
    <li className="list-row grid-cols-1 w-full p-0 border-b border-base-300 last:border-b-0">
      <details className="collapse collapse-arrow min-w-0 w-full rounded-none">
        <summary className="collapse-title grid grid-cols-[minmax(0,1fr)_auto] items-start gap-3 px-3 py-3 pr-10 sm:px-4 sm:pr-10">
          <div className="min-w-0">
            <Link
              href={
                effort.playback_status === "ready"
                  ? `/segments/${effort.segment_id}?efforts=${effort.id}`
                  : `/segments/${effort.segment_id}`
              }
              className="truncate text-base font-semibold text-base-content transition hover:text-primary"
            >
              {effort.title}
            </Link>
            <p className="mt-1 text-xs text-base-content/60">
              Time &amp; results
            </p>
          </div>
          <EffortAchievement rank={effort.personal_rank} />
        </summary>
        <div className="collapse-content px-3 pb-4 sm:px-4">
          <ActivityEffortFacts effort={effort} />
          <ActivityEffortSelection effort={effort} />
        </div>
      </details>
    </li>
  );
}
