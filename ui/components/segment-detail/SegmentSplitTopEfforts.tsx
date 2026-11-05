import Link from "next/link";
import type { SplitSection } from "@/lib/segmentSplits";
import { splitSeconds } from "@/lib/segmentSplits";
export default function SegmentSplitTopEfforts({
  efforts,
}: {
  efforts: SplitSection["top"];
}) {
  return (
    <details className="mt-1 text-xs">
      <summary>Top splits</summary>
      <ol className="mt-2 space-y-1">
        {efforts.map((effort, index) => (
          <li key={effort.effort_id}>
            {index + 1}. {splitSeconds(effort.seconds)} ·{" "}
            <Link
              className="link link-hover"
              href={"/activities/" + effort.activity_id}
            >
              {effort.title}
            </Link>
          </li>
        ))}
      </ol>
    </details>
  );
}
