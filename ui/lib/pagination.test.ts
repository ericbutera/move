import { expect, test } from "vitest";
import { paginationButtons } from "./pagination";
import { initialCursorHistory, navigateCursorPage } from "./cursorPagination";

test("numbered pagination centers a bounded range and offers first/last navigation", () => {
  const buttons = paginationButtons({ page: 6, total: 110, perPage: 10 });
  expect(buttons.map((button) => button.text)).toEqual([
    "«",
    "‹",
    "4",
    "5",
    "6",
    "7",
    "8",
    "›",
    "»",
  ]);
  expect(buttons.find((button) => button.current)?.target).toBe(6);
  expect(buttons.at(-1)?.target).toBe(11);
  expect(paginationButtons({ page: 1, total: 10, perPage: 10 })).toEqual([]);
});

test("cursor pagination exposes only known and next pages without claiming a last page", () => {
  const buttons = paginationButtons({
    page: 6,
    cursor: { knownPages: 6, hasNextPage: true },
  });
  expect(buttons.some((button) => button.label === "Last page")).toBe(false);
  expect(buttons.find((button) => button.label === "Next page")?.target).toBe(
    7,
  );
  expect(buttons.some((button) => button.target > 7)).toBe(false);
  const terminal = paginationButtons({
    page: 6,
    cursor: { knownPages: 6, hasNextPage: false },
  });
  expect(terminal.some((button) => button.label === "Next page")).toBe(false);
});

test("cursor history supports numbered back navigation and rejects unknown pages", () => {
  const first = initialCursorHistory();
  expect(navigateCursorPage(first, 2, null)).toBe(first);
  expect(navigateCursorPage(first, 4, "second")).toBe(first);
  const second = navigateCursorPage(first, 2, "second");
  const third = navigateCursorPage(second, 3, "third");
  const back = navigateCursorPage(third, 1);
  expect(back.page).toBe(1);
  expect(back.cursors[2]).toBe("third");
  expect(navigateCursorPage(back, 3).page).toBe(3);
  expect(navigateCursorPage(back, 2, "second").cursors).toEqual(third.cursors);
  const refreshed = navigateCursorPage(back, 2, "new-second");
  expect(refreshed.cursors).toEqual(["", "new-second"]);
  expect(navigateCursorPage(refreshed, -1)).toBe(refreshed);
});
