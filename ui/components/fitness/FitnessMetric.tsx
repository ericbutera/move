import InfoTooltip from "../ui/InfoTooltip";
import { fitnessNumber } from "@/lib/fitness";
import type { FitnessMetric as Metric } from "@/lib/fitnessSummary";
export default function FitnessMetric({ metric }: { metric: Metric }) {
  return (
    <div className="stat rounded-box bg-base-200 px-4 py-3 shadow-sm">
      <dt className="stat-title flex items-center gap-1.5">
        <span>{metric.label}</span>
        <InfoTooltip
          label={metric.label + " details"}
          tip={metric.description}
        />
      </dt>
      <dd className="flex items-center gap-3">
        <span
          className="stat-value text-2xl tabular-nums"
          style={{ color: metric.accent }}
        >
          {fitnessNumber(metric.value)}
        </span>
        {metric.badge && (
          <span className={"badge " + metric.badge.className}>
            {metric.badge.label}
          </span>
        )}
      </dd>
      {metric.detail && <dd className="stat-desc truncate">{metric.detail}</dd>}
    </div>
  );
}
