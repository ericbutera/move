"use client";
import { useState } from "react";
export function useActivityMapVisibility(climbs: string[]) {
  const selected = climbs.join(",");
  const [visible, setVisible] = useState({
    segments: true,
    climbs: !!selected,
  });
  const [previous, setPrevious] = useState(selected);
  if (previous !== selected) {
    setPrevious(selected);
    if (selected) setVisible((current) => ({ ...current, climbs: true }));
  }
  return { visible, setVisible };
}
