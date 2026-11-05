export type HeatmapDatePreset = "all" | "year" | "month";
const LAST_MONTH_DAYS = 30;
// The API's upper bound is exclusive; include today by ending at tomorrow's UTC midnight.
export function heatmapDatePreset(preset: HeatmapDatePreset, now = new Date()) {
  if (preset === "all") return { from: "", to: "" };
  const from = new Date(
    Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate()),
  );
  const to = new Date(from);
  to.setUTCDate(to.getUTCDate() + 1);
  if (preset === "year") from.setUTCMonth(0, 1);
  else from.setUTCDate(from.getUTCDate() - (LAST_MONTH_DAYS - 1));
  return { from: from.toISOString(), to: to.toISOString() };
}
