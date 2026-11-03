import { formatDuration } from "@/lib/activityFormatting";
import { heartRateZoneRange, zoneShare } from "@/lib/heartRateZones";
import type { HeartRateZone } from "@/lib/activityAnalysis";

const colors = [
  "bg-sky-500",
  "bg-emerald-500",
  "bg-lime-500",
  "bg-amber-500",
  "bg-rose-500",
];

export default function ActivityZoneRow({
  zone,
  index,
}: {
  zone: HeartRateZone;
  index: number;
}) {
  return (
    <div className="grid gap-2 sm:grid-cols-[minmax(0,12rem)_minmax(0,1fr)_auto] sm:items-center">
      <div className="min-w-0">
        <div className="flex items-center gap-2">
          <span className="badge badge-ghost badge-sm">{zone.label}</span>
          <span className="truncate text-xs text-base-content/60">
            {heartRateZoneRange(zone)}
          </span>
        </div>
      </div>
      <div className="flex items-center gap-3">
        <div className="h-3 flex-1 overflow-hidden rounded-full bg-base-200">
          <div
            className={`h-full rounded-full transition-[width] ${colors[index % colors.length]}`}
            style={{
              width: `${Math.max(0, Math.min(zone.share_percent, 100))}%`,
            }}
          />
        </div>
        <span className="w-12 text-right text-xs font-medium text-base-content/60">
          {zoneShare(zone.share_percent)}
        </span>
      </div>
      <div className="text-sm font-medium text-base-content sm:min-w-24 sm:text-right">
        {formatDuration(zone.duration_seconds)}
      </div>
    </div>
  );
}
