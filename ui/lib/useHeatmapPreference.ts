"use client";
import { useState, useSyncExternalStore } from "react";
const event = "move-heatmap-preference";
function subscribe(notify: () => void) {
  window.addEventListener("storage", notify);
  window.addEventListener(event, notify);
  return () => {
    window.removeEventListener("storage", notify);
    window.removeEventListener(event, notify);
  };
}
function readPreference<T>(
  key: string,
  parse: (raw: string | null) => T,
  fallback: T,
) {
  try {
    return parse(localStorage.getItem(key));
  } catch {
    return fallback;
  }
}
export function useHeatmapPreference<T extends string | number>(
  key: string,
  parse: (raw: string | null) => T,
  fallback: T,
) {
  const [unavailable, setUnavailable] = useState(fallback);
  const value = useSyncExternalStore(
    subscribe,
    () => readPreference(key, parse, unavailable),
    () => fallback,
  );
  function setValue(next: T) {
    try {
      localStorage.setItem(key, String(next));
      window.dispatchEvent(new Event(event));
    } catch {
      setUnavailable(next);
    }
  }
  return { value, setValue };
}
