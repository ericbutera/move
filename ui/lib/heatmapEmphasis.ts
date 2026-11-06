export const HEATMAP_EMPHASIS_KEY = "move-heatmap-emphasis";
export function parseHeatmapEmphasis(raw: string | null) {
  const value = Number(raw?.trim() || NaN);
  return Number.isFinite(value) && value >= -100 && value <= 100
    ? Math.round(value)
    : 100;
}
export function emphasisLabel(value: number) {
  if (value === 0) return "All equally";
  return `${value < 0 ? "Less ridden" : "More ridden"} · ${Math.abs(value)}%`;
}
export function emphasisOpacity(opacity: number, value: number) {
  const original = Math.round(opacity * 255);
  const base = value < 0 ? 355 - original : original;
  return (255 + Math.trunc(((base - 255) * Math.abs(value)) / 100)) / 255;
}
