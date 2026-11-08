import { alphabeticalSegments, type Segment } from "@/lib/segments";
function optionLabel(segment: Segment) {
  const count = segment.statistics?.timed_effort_count;
  const history = count == null ? "Awaiting results" : count + " timed efforts";
  return segment.title + " (" + history + ")";
}
export default function SegmentReportOptions({
  segments,
  selected,
}: {
  segments: Segment[];
  selected?: Segment;
}) {
  const choices =
    selected && !segments.some((segment) => segment.id === selected.id)
      ? [selected, ...segments]
      : segments;
  const sorted = alphabeticalSegments(choices);
  return (
    <>
      {sorted.map((segment) => (
        <option
          key={segment.id}
          value={segment.id}
          disabled={!segment.statistics?.timed_effort_count}
        >
          {optionLabel(segment)}
        </option>
      ))}
    </>
  );
}
