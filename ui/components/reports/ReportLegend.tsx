import { REPORT_COLORS } from "@/lib/reports";
import { sportLabel } from "@/lib/activitySummary";
export default function ReportLegend({ sports }: { sports: string[] }) {
  return (
    <div
      className="max-w-full overflow-x-auto pb-2 focus-visible:outline focus-visible:outline-primary"
      role="region"
      aria-label="Chart legend"
      tabIndex={0}
    >
      <ul className="flex w-max min-w-full items-center justify-center gap-4 text-xs">
        {sports.map((sport, index) => (
          <li
            key={sport}
            className="inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap"
          >
            <span
              className="size-2.5 shrink-0 rounded-sm"
              style={{
                backgroundColor: REPORT_COLORS[index % REPORT_COLORS.length],
              }}
              aria-hidden="true"
            />
            {sportLabel(sport)}
          </li>
        ))}
      </ul>
    </div>
  );
}
