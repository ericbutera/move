const earnedLabels = new Map([
  ["first", "First effort"],
  ["personal-best", "PR earned"],
  ["matched-best", "Matched PR earned"],
]);

export function earnedAwardLabel(award?: string | null) {
  return earnedLabels.get(award ?? "") ?? null;
}

export function personalRankLabel(rank: number | null) {
  if (rank == null || !Number.isInteger(rank) || rank < 1 || rank > 10)
    return null;
  switch (rank) {
    case 1:
      return "PR";
    case 2:
      return "2nd best";
    case 3:
      return "3rd best";
    default:
      return `Personal #${rank}`;
  }
}
