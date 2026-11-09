import type { useSegmentProgress } from "@/lib/useSegmentProgress";
import SegmentProgressStep from "./SegmentProgressStep";
import SegmentProgressPeriodLabel from "./SegmentProgressPeriodLabel";
const EMPTY_WINDOW = { previous_date: "", next_date: "" };
type Props = { state: ReturnType<typeof useSegmentProgress> };
export default function SegmentProgressPeriodControl({ state }: Props) {
  const data = state.query.isPlaceholderData ? undefined : state.data;
  const dates = data ?? EMPTY_WINDOW;
  const disabled = state.range === "all" || !data;
  const change = (date: string) => state.navigate("date", date);
  return (
    <div
      className="join ml-auto flex w-full max-w-md items-center sm:w-auto"
      role="group"
      aria-label="Progress period navigation"
    >
      <SegmentProgressStep
        direction="previous"
        date={dates.previous_date}
        disabled={disabled || !dates.previous_date}
        change={change}
      />
      <SegmentProgressPeriodLabel data={data} range={state.range} />
      <SegmentProgressStep
        direction="next"
        date={dates.next_date}
        disabled={disabled || !dates.next_date}
        change={change}
      />
    </div>
  );
}
