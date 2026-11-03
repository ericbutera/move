export type PaginationOptions = {
  page: number;
  perPage?: number;
  total?: number;
  cursor?: { knownPages: number; hasNextPage: boolean };
  visiblePages?: number;
};

export type PageButton = {
  target: number;
  label: string;
  text: string;
  current?: boolean;
};

function pageCount({
  page,
  perPage = 1,
  total = 0,
  cursor,
}: PaginationOptions) {
  if (cursor)
    return Math.max(cursor.knownPages, page + Number(cursor.hasNextPage));
  return Math.max(1, Math.ceil(total / Math.max(1, perPage)));
}

function pageWindow(page: number, total: number, visible: number) {
  const count = Math.max(1, Math.min(visible, total));
  const start = Math.min(
    Math.max(1, page - Math.floor(count / 2)),
    total - count + 1,
  );
  return Array.from({ length: count }, (_, index) => start + index);
}

export function paginationButtons(options: PaginationOptions): PageButton[] {
  const total = pageCount(options);
  if (total <= 1) return [];
  const pages = pageWindow(options.page, total, options.visiblePages ?? 5);
  const buttons: PageButton[] = pages.map((target) => ({
    target,
    label: String(target),
    text: String(target),
    current: target === options.page,
  }));
  if (pages.length === total) return buttons;
  if (options.page > 1)
    buttons.unshift(
      { target: 1, label: "First page", text: "«" },
      { target: options.page - 1, label: "Previous page", text: "‹" },
    );
  if (options.page < total) {
    buttons.push({ target: options.page + 1, label: "Next page", text: "›" });
    if (!options.cursor)
      buttons.push({ target: total, label: "Last page", text: "»" });
  }
  return buttons;
}
