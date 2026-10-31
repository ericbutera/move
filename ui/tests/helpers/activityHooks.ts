import { vi } from "vitest";
import { useUploadStatus } from "@/lib/uploads/useUploadStatus";
import { useActivityUpload } from "@/lib/uploads/useActivityUpload";
import { activityKeys, type ImportResult } from "@/lib/activities/types";

import { authUserFactory } from "../fixtures/auth";
import { activityFactory } from "../fixtures/activities";
import { createQueryClient, renderHookWithClient } from "./render";
import { mockImportRequests } from "./activities";

export function renderUploadStatus(outcome: Partial<ImportResult> = {}) {
  const userID = authUserFactory.build().id;
  const fetchMock = mockImportRequests(outcome);
  const client = createQueryClient();
  const activitiesKey = activityKeys(userID);
  client.setQueryData(activitiesKey, activityFactory.buildList(1));
  return {
    ...renderHookWithClient(() => useUploadStatus(userID), { client }),
    fetchMock,
    activitiesKey,
  };
}

export function renderActivityUpload() {
  const userID = authUserFactory.build().id;
  const onUploaded = vi.fn();
  return {
    ...renderHookWithClient(() => useActivityUpload(userID, onUploaded)),
    onUploaded,
  };
}
