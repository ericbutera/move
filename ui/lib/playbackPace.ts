export const PLAYBACK_PACES = [
  { key: "slow", label: "Slow", multiplier: 1.5 },
  { key: "auto", label: "Auto", multiplier: 1 },
  { key: "fast", label: "Fast", multiplier: 0.65 },
] as const;
export type PlaybackPace = (typeof PLAYBACK_PACES)[number]["key"];
const AUTO_MIN_SECONDS = 25;
const TARGET_MAX_SECONDS = 120;
const MINUTE_SECONDS = 60;
const AUTO_TARGETS = [
  [10, 25],
  [30, 35],
  [60, 45],
  [Infinity, 60],
] as const;
export function comparisonPlaybackRate(duration: number, pace: PlaybackPace) {
  if (duration <= 0) return 1;
  const auto =
    duration <= AUTO_MIN_SECONDS
      ? duration
      : AUTO_TARGETS.find(
          ([minutes]) => duration <= minutes * MINUTE_SECONDS,
        )![1];
  const multiplier = PLAYBACK_PACES.find(
    (option) => option.key === pace,
  )!.multiplier;
  const target = Math.min(
    TARGET_MAX_SECONDS,
    Math.max(auto * multiplier, Math.min(duration, AUTO_MIN_SECONDS)),
  );
  return duration / target;
}
