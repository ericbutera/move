import type { LiveRow } from "@/lib/segmentDetail";
import { gapLabel, liveSpeedLabel } from "@/lib/effortLabels";
import { useUnitSystem } from "@/lib/unitPreferences";
import EffortMarker from "./EffortMarker";
import RemoveEffortButton from "./RemoveEffortButton";
import ComparisonAthleteName from "./ComparisonAthleteName";
type Props = { row: LiveRow; rider: string; remove: (id: string) => void };
export default function ComparisonAthleteRow({ row, rider, remove }: Props) {
  const units = useUnitSystem();
  const heartRate = row.telemetry?.heart_rate_bpm;
  return (
    <tr
      className="group border-t border-base-300"
      data-effort-id={row.effort.id}
    >
      <td className="py-3 pl-3">
        <EffortMarker row={row} />
      </td>
      <td className="max-w-32 px-2 py-3">
        <ComparisonAthleteName row={row} rider={rider} />
      </td>
      <td
        className={
          "px-2 text-right tabular-nums " +
          (row.isLeader ? "text-success" : "text-error")
        }
      >
        {gapLabel(row)}
      </td>
      <td className="whitespace-nowrap px-2 text-right text-xs tabular-nums">
        {liveSpeedLabel(row, units)}
      </td>
      <td className="px-2 text-right text-xs tabular-nums">
        {heartRate == null ? "--" : Math.round(heartRate)}
      </td>
      <td className="pr-3">
        <RemoveEffortButton effort={row.effort} remove={remove} />
      </td>
    </tr>
  );
}
