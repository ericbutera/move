import { vi } from "vitest";
import { useActivityUpload } from "@/lib/uploads/useActivityUpload";
import { renderHookWithClient } from "./render";

export function renderActivityUpload() {
  const onUploaded = vi.fn();
  return {
    ...renderHookWithClient(() => useActivityUpload(onUploaded)),
    onUploaded,
  };
}
