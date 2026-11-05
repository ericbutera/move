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

export function personalRankTone(rank: number | null) {
  switch (rank) {
    case 1:
      return "border-amber-400 bg-amber-100 text-amber-900 dark:border-amber-500 dark:bg-amber-950 dark:text-amber-200";
    case 2:
      return "border-slate-400 bg-slate-200 text-slate-800 dark:border-slate-500 dark:bg-slate-800 dark:text-slate-200";
    case 3:
      return "border-orange-400 bg-orange-100 text-orange-900 dark:border-orange-500 dark:bg-orange-950 dark:text-orange-200";
    default:
      return "badge-ghost";
  }
}
