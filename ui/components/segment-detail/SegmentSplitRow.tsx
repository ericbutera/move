"use client";
import Link from "next/link";
import SegmentSplitSelector from "./SegmentSplitSelector";
import {
  splitSeconds,
  type SplitSection,
  type SplitControls,
} from "@/lib/segmentSplits";
import { formatSpeed } from "@/lib/activityFormatting";
import { useUnitSystem } from "@/lib/unitPreferences";
import SegmentSplitTopEfforts from "./SegmentSplitTopEfforts";
type Props = { section: SplitSection; count: number; controls: SplitControls };
export default function SegmentSplitRow({ section, count, controls }: Props) {
  const units = useUnitSystem();
  const best = section.best;
  if (!best) return null;
  return (
    <tr
      className={controls.active === section.number ? "bg-primary/10" : ""}
      onMouseEnter={() => controls.hover(section.number)}
      onMouseLeave={() => controls.hover(null)}
    >
      <th scope="row">
        <SegmentSplitSelector
          section={section}
          count={count}
          controls={controls}
        />
      </th>
      <td>{splitSeconds(section.selected_seconds)}</td>
      <td>{splitSeconds(best.seconds)}</td>
      <td className="text-success">
        {splitSeconds(section.available_seconds)}
      </td>
      <td>
        <Link
          className="link link-hover"
          href={"/activities/" + best.activity_id}
        >
          {best.title}
        </Link>
        <SegmentSplitTopEfforts efforts={section.top} />
      </td>
      <td>{formatSpeed(section.selected_speed_mps, units)}</td>
    </tr>
  );
}
