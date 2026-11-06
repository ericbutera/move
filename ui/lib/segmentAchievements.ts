export function earnedAwardLabel(award?: string | null, rank?: number | null) {
  return earnedRankLabel(earnedPersonalRank(award, rank));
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

const awardRanks = new Map([
  ["first", 1],
  ["personal-best", 1],
  ["matched-best", 1],
  ["second-best", 2],
  ["third-best", 3],
]);
export function earnedPersonalRank(
  award?: string | null,
  rank?: number | null,
) {
  const saved = rank ?? awardRanks.get(award ?? "") ?? null;
  return personalRankLabel(saved) ? saved : null;
}

export function earnedRankLabel(rank: number | null) {
  if (!personalRankLabel(rank)) return null;
  if (rank === 1) return "PR";
  if (rank === 2) return "2nd";
  if (rank === 3) return "3rd";
  return `${rank}th`;
}

export function earnedAwardColor(award?: string | null, rank?: number | null) {
  switch (earnedPersonalRank(award, rank)) {
    case 1:
      return "text-amber-500";
    case 2:
      return "text-slate-400";
    case 3:
      return "text-orange-500";
    default:
      return "text-primary";
  }
}

export const CURRENT_PERSONAL_RANK_HELP =
  "Personal is your current rank across your own saved efforts on this segment.";
export const EARNED_PERSONAL_RANK_HELP =
  "Earned is the personal rank saved when this effort was recorded. Later results do not erase it.";

export const OVERALL_RANK_HELP =
  "Overall is the global top ten, with one fastest effort per rider. First place is KOM.";
export function overallRankLabel(rank?: number | null) {
  if (rank == null || !Number.isInteger(rank) || rank < 1 || rank > 10)
    return null;
  return rank === 1 ? "KOM" : `Overall #${rank}`;
}
