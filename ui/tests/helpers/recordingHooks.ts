import { importSelectionFactory, appConfigFactory } from "../fixtures";
import { vi } from "vitest";
import { act } from "@testing-library/react";
import { useUploadStatus } from "@/lib/uploads/useUploadStatus";
import { useRecordingUpload } from "@/lib/uploads/useRecordingUpload";
import { activityKeys, type ImportResult } from "@/lib/activities/types";
import type { ImportSelection } from "@/lib/uploads/importApi";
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

type ImportHook = ReturnType<typeof renderUploadStatus>["result"];
export function performUploadAction(
  result: ImportHook,
  selection: ImportSelection,
) {
  act(() => result.current.action.mutate(selection));
}

export function renderRecordingUpload() {
  const userID = authUserFactory.build().id;
  const onUploaded = vi.fn();
  return {
    ...renderHookWithClient(() => useRecordingUpload(userID, onUploaded)),
    onUploaded,
  };
}

export function importRequestFixture() {
  return {
    fetchMock: mockImportRequests(),
    selection: importSelectionFactory.build({ allowDuplicates: true }),
    apiURL: appConfigFactory.build().API_URL,
    signal: new AbortController().signal,
  };
}
