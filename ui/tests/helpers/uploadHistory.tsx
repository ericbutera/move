import { vi } from "vitest";
import userEvent from "@testing-library/user-event";
import Detail from "@/components/uploads/Detail";
import { apiClient } from "@/lib/apiClient";
import { DEFAULT_CONFIG } from "@/lib/config";
import type { ActivityImport } from "@/lib/uploads/importApi";
import { useUploadHistoryDetail } from "@/lib/uploads/useUploadHistoryDetail";
import { uploadHistoryFactory } from "../fixtures/uploadHistory";
import { activityPageFactory } from "../fixtures/activities";
import { uploadHistoryPageFactory } from "../fixtures/uploadHistory";
import History from "@/components/uploads/History";
import { importCommandFactory } from "../fixtures/uploads";
import {
  createQueryClient,
  renderHookWithClient,
  renderWithClient,
} from "./render";

function historyClient(overrides: Partial<ActivityImport>) {
  const upload = uploadHistoryFactory.build(overrides);
  const client = createQueryClient();
  const $api = apiClient(DEFAULT_CONFIG.API_URL);
  const activitiesKey = $api.queryOptions("get", "/activities", {
    params: { query: { activity_type: "run" } },
  }).queryKey;
  const historyKey = $api.queryOptions("get", "/activities/import", {
    params: { query: { page: 2, per_page: 20 } },
  }).queryKey;
  client.setQueryData(activitiesKey, {
    pages: [activityPageFactory.build()],
    pageParams: [null],
  });
  client.setQueryData(historyKey, uploadHistoryPageFactory.build());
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
  return { upload, client, activitiesKey, historyKey, fetchMock };
}

export function renderUploadDetail(overrides: Partial<ActivityImport>) {
  const setup = historyClient(overrides);
  return {
    ...setup,
    ...renderWithClient(<Detail id={setup.upload.id} />, {
      client: setup.client,
    }),
    user: userEvent.setup(),
  };
}

export function renderUploadDetailStatus(overrides: Partial<ActivityImport>) {
  const setup = historyClient(overrides);
  return {
    ...setup,
    ...renderHookWithClient(() => useUploadHistoryDetail(setup.upload.id), {
      client: setup.client,
    }),
  };
}

export function renderUploadHistory(pages: ActivityImport[][]) {
  vi.stubGlobal(
    "fetch",
    vi.fn<typeof fetch>().mockImplementation(async (input) => {
      const page = Number(
        new URL((input as Request).url).searchParams.get("page"),
      );
      return Response.json(
        uploadHistoryPageFactory.build({
          data: pages[page - 1],
          metadata: {
            page,
            per_page: 20,
            total: pages.flat().length,
            total_pages: pages.length,
          },
        }),
      );
    }),
  );
  return {
    ...renderWithClient(<History />),
    user: userEvent.setup(),
  };
}
