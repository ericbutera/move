"use client";

import { useEffect, useRef, useState } from "react";
import { useTheme } from "next-themes";
import { createActivityMap } from "./activityMap";
import type { components } from "./openapi";

export function useActivityMap(
  route: components["schemas"]["Route"],
  overlay?: components["schemas"]["Route"],
) {
  const ref = useRef<HTMLDivElement>(null);
  const { resolvedTheme = "light" } = useTheme();
  const [error, setError] = useState(false);
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    if (!ref.current) return;
    try {
      return createActivityMap(ref.current, route, {
        theme: resolvedTheme,
        overlay,
        onError: () => setError(true),
        onLoad: () => setError(false),
      });
    } catch {
      // WebGL may be unavailable; preserve the saved route as a static preview.
      queueMicrotask(() => setError(true));
    }
  }, [route, overlay, resolvedTheme, attempt]);
  function retry() {
    setError(false);
    setAttempt((current) => current + 1);
  }
  return { ref, error, retry };
}
