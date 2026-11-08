const RED_HEAT_STOPS = [
  { intensity: 100, channels: [120, 0, 24] },
  { intensity: 155, channels: [217, 39, 39] },
  { intensity: 195, channels: [249, 120, 42] },
  { intensity: 225, channels: [255, 201, 107] },
  { intensity: 255, channels: [255, 248, 231] },
] as const;

function rgb(channels: readonly number[]) {
  return `rgb(${channels.join(", ")})`;
}

export const RED_HEAT_GRADIENT = `linear-gradient(90deg, ${RED_HEAT_STOPS.map(
  (stop) => `${rgb(stop.channels)} ${((stop.intensity - 100) / 155) * 100}%`,
).join(", ")})`;

export function redHeatColor(opacity: number) {
  const intensity = Math.max(100, Math.min(255, Math.round(opacity * 255)));
  const upper = RED_HEAT_STOPS.findIndex((stop) => intensity <= stop.intensity);
  if (upper <= 0) return rgb(RED_HEAT_STOPS[0].channels);
  const start = RED_HEAT_STOPS[upper - 1];
  const end = RED_HEAT_STOPS[upper];
  const progress =
    (intensity - start.intensity) / (end.intensity - start.intensity);
  return rgb(
    start.channels.map((value, index) =>
      Math.round(value + (end.channels[index] - value) * progress),
    ),
  );
}
