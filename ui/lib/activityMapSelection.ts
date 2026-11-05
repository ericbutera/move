export type OverlayKind = "segments" | "climbs";
const singular = { segments: "segment", climbs: "climb" };
export function selectedMapIds(params: URLSearchParams, kind: OverlayKind) {
  return [
    ...new Set(
      [
        ...(params.get(kind)?.split(",") ?? []),
        params.get(singular[kind]) ?? "",
      ].filter(Boolean),
    ),
  ];
}
export function toggleMapSelection(
  params: URLSearchParams,
  kind: OverlayKind,
  id: string,
) {
  const next = new URLSearchParams(params),
    selected = selectedMapIds(params, kind);
  const values = selected.includes(id)
    ? selected.filter((value) => value !== id)
    : [...selected, id];
  next.delete(singular[kind]);
  next.delete("efforts");
  if (values.length) next.set(kind, values.join(","));
  else next.delete(kind);
  return next;
}
export function clearMapSelection(params: URLSearchParams) {
  const next = new URLSearchParams(params);
  for (const key of ["segments", "segment", "climbs", "climb", "efforts"])
    next.delete(key);
  return next;
}
