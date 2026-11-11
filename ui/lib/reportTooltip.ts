import type { TooltipContentProps } from "recharts";
type TooltipPayload = TooltipContentProps<number, string>["payload"];
function sortValue(item: TooltipPayload[number]) {
  return typeof item.value === "number" ? item.value : Number.NEGATIVE_INFINITY;
}
export function sortReportTooltip(payload: TooltipPayload) {
  return payload
    .slice()
    .sort((left, right) => sortValue(right) - sortValue(left));
}
