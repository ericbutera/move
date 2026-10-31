import { vi } from "vitest";
import userEvent from "@testing-library/user-event";
import Detail from "@/components/uploads/Detail";
import { activityKeys } from "@/lib/activities/types";
import type { ActivityImport } from "@/lib/uploads/importApi";
import { useUploadHistoryDetail } from "@/lib/uploads/useUploadHistoryDetail";
import { uploadHistoryFactory } from "../fixtures/uploadHistory";
import { authUserFactory } from "../fixtures/auth";
import { activityFactory } from "../fixtures/activities";
import { importCommandFactory } from "../fixtures/uploads";
import {
  createQueryClient,
  renderHookWithClient,
  renderWithClient,
} from "./render";

function historyClient(overrides: Partial<ActivityImport>) {
  const upload = uploadHistoryFactory.build(overrides);
  const userID = authUserFactory.build().id;
  const client = createQueryClient();
  const activitiesKey = activityKeys(userID);
  client.setQueryData(activitiesKey, activityFactory.buildList(1));
  const fetchMock = vi
    .fn<typeof fetch>()
    .mockImplementation(async (input) =>
      Response.json(
        (input as Request).method === "POST"
          ? importCommandFactory.build()
          : upload,
      ),
    );
  vi.stubGlobal("fetch", fetchMock);
  return { upload, userID, client, activitiesKey, fetchMock };
}

export function renderUploadDetail(overrides: Partial<ActivityImport>) {
  const setup = historyClient(overrides);
  return {
    ...setup,
    ...renderWithClient(<Detail userID={setup.userID} id={setup.upload.id} />, {
      client: setup.client,
    }),
    user: userEvent.setup(),
  };
}

export function renderUploadDetailStatus(overrides: Partial<ActivityImport>) {
  const setup = historyClient(overrides);
  return {
    ...setup,
    ...renderHookWithClient(
      () => useUploadHistoryDetail(setup.userID, setup.upload.id),
      { client: setup.client },
    ),
  };
}
