export type CursorHistory = { page: number; cursors: string[] };

export function initialCursorHistory(): CursorHistory {
  return { page: 1, cursors: [""] };
}

export function navigateCursorPage(
  history: CursorHistory,
  target: number,
  nextCursor?: string | null,
): CursorHistory {
  if (!Number.isSafeInteger(target) || target < 1 || target === history.page)
    return history;
  if (target === history.page + 1 && nextCursor) {
    if (history.cursors[target - 1] === nextCursor)
      return { ...history, page: target };
    return {
      page: target,
      cursors: [...history.cursors.slice(0, target - 1), nextCursor],
    };
  }
  if (target > history.cursors.length) return history;
  return { ...history, page: target };
}
