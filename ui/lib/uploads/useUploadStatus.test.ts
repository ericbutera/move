import { expect, it } from "vitest";
import { act, waitFor } from "@testing-library/react";
import { importSelectionFactory, sourceID } from "@/tests/fixtures/uploads";
import {
  renderUploadStatus,
  performUploadAction,
} from "@/tests/helpers/recordingHooks";
import { capturedRequest, requestQuery } from "@/tests/helpers/http";

it("reads server-owned processing without submitting an import", async () => {
  const { result, fetchMock } = renderUploadStatus();

  act(() => result.current.watch(sourceID));

  await waitFor(() =>
    expect(result.current.status.data?.status).toBe("processing"),
  );
  expect(
    fetchMock.mock.calls.every(
      ([input]) => (input as Request).method === "GET",
    ),
  ).toBe(true);
});

it("refreshes saved activities after server publication", async () => {
  const { result, client, activitiesKey } = renderUploadStatus({
    status: "imported",
  });

  act(() => result.current.watch(sourceID));

  await waitFor(() =>
    expect(result.current.status.data?.status).toBe("imported"),
  );
  expect(client.getQueryState(activitiesKey)?.isInvalidated).toBe(true);
});

it("preserves the saved list when a duplicate needs review", async () => {
  const { result, client, activitiesKey } = renderUploadStatus({
    status: "rejected_duplicate",
  });

  act(() => result.current.watch(sourceID));

  await waitFor(() =>
    expect(result.current.status.data?.status).toBe("rejected_duplicate"),
  );
  expect(client.getQueryState(activitiesKey)?.isInvalidated).toBe(false);
});

it("posts only the explicit duplicate approval and polls its decision", async () => {
  const { result, fetchMock } = renderUploadStatus({
    status: "rejected_duplicate",
  });
  act(() => result.current.watch(sourceID));
  await waitFor(() =>
    expect(result.current.status.data?.status).toBe("rejected_duplicate"),
  );

  performUploadAction(
    result,
    importSelectionFactory.build({ allowDuplicates: true }),
  );

  await waitFor(() =>
    expect(requestQuery(fetchMock, -1).get("allow_duplicates")).toBe("true"),
  );
});

it("retries a lost explicit action with the same upload and permission", async () => {
  const { result, fetchMock } = renderUploadStatus();
  fetchMock.mockRejectedValueOnce(new Error("Connection interrupted"));
  const selection = importSelectionFactory.build();
  performUploadAction(result, selection);
  await waitFor(() => expect(result.current.action.isError).toBe(true));

  performUploadAction(result, selection);

  await waitFor(() =>
    expect(result.current.status.data?.status).toBe("processing"),
  );
  const first = capturedRequest(fetchMock),
    retry = capturedRequest(fetchMock, 1);
  expect(retry.url).toBe(first.url);
  expect(await retry.json()).toEqual(await first.json());
});
