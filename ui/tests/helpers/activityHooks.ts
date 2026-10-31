import { vi } from "vitest";
import { useActivityUpload } from "@/lib/uploads/useActivityUpload";
import { authUserFactory } from "../fixtures/auth";
import { renderHookWithClient } from "./render";

export function renderActivityUpload() {
  const userID = authUserFactory.build().id;
  const onUploaded = vi.fn();
  return {
    ...renderHookWithClient(() => useActivityUpload(userID, onUploaded)),
    onUploaded,
  };
}
