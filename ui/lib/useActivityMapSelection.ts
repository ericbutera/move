"use client";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import {
  selectedMapIds,
  toggleMapSelection,
  clearMapSelection,
  type OverlayKind,
} from "./activityMapSelection";
export function useActivityMapSelection() {
  const params = useSearchParams(),
    router = useRouter(),
    path = usePathname();
  const current = new URLSearchParams(params);
  function navigate(next: URLSearchParams) {
    router.replace(
      path + (next.size ? "?" + next.toString() : "") + "#activity-route-map",
      { scroll: false },
    );
  }
  return {
    segments: selectedMapIds(current, "segments"),
    climbs: selectedMapIds(current, "climbs"),
    toggle: (kind: OverlayKind, id: string) =>
      navigate(toggleMapSelection(current, kind, id)),
    clear: () => navigate(clearMapSelection(current)),
  };
}
