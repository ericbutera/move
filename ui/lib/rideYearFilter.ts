export function recentRideYears(now = new Date()) {
  return Array.from({ length: 5 }, (_, index) =>
    String(now.getFullYear() - index),
  );
}
export function rideYearBounds(year: string) {
  if (!year) return {};
  return {
    from: new Date(Number(year), 0, 1).toISOString(),
    to: new Date(Number(year) + 1, 0, 1).toISOString(),
  };
}
export function rideYearSearch(params: URLSearchParams, year: string) {
  const next = new URLSearchParams(params);
  if (year) next.set("year", year);
  else next.delete("year");
  for (const key of ["page", "from", "to", "sort"]) next.delete(key);
  return next;
}
