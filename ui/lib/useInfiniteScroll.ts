"use client";

import { useEffect, useRef } from "react";
import { observeMore } from "./observeMore";

export function useInfiniteScroll(enabled: boolean, loadMore: () => void) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (enabled && ref.current) return observeMore(ref.current, loadMore);
  }, [enabled, loadMore]);
  return ref;
}
