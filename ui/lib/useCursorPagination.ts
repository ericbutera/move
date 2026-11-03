"use client";

import { useState } from "react";
import { initialCursorHistory, navigateCursorPage } from "./cursorPagination";

export function useCursorPagination() {
  const [history, setHistory] = useState(initialCursorHistory);
  function navigate(page: number, nextCursor?: string | null) {
    setHistory((current) => navigateCursorPage(current, page, nextCursor));
  }
  return {
    page: history.page,
    cursor: history.cursors[history.page - 1],
    knownPages: history.cursors.length,
    navigate,
    reset: () => setHistory(initialCursorHistory()),
  };
}
