const descriptions: Record<string, string> = {
  "heart-rate-zones":
    "Estimated cycling load from recorded duration and time in your configured heart-rate zones.",
  "heart-rate-ratio":
    "Estimated cycling load from duration and recorded average and maximum heart rate.",
  "heart-rate-default-maximum":
    "Estimated cycling load from duration and average heart rate using a default maximum.",
  "duration-assumption":
    "Estimated cycling load from duration using an assumed intensity because average heart rate is unavailable.",
};

export function relativeEffortDescription(method?: string) {
  return (
    descriptions[method ?? ""] ??
    "Relative effort estimates cycling load. No estimate is available yet."
  );
}
