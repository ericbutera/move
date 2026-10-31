import { expect, it } from "vitest";
import { act, waitFor } from "@testing-library/react";
import { importSelectionFactory, sourceID } from "@/tests/fixtures/uploads";
import {
  renderUploadStatus,
  performUploadAction,
} from "@/tests/helpers/recordingHooks";
import { requestQuery } from "@/tests/helpers/http";

it("reads the servers processing decision", async () => {
  const { result } = renderUploadStatus();
  act(() => result.current.watch(sourceID));
  await waitFor(() =>
    expect(result.current.status.data?.status).toBe("processing"),
  );
});

it("refreshes saved activities after publication", async () => {
  const { result, client, activitiesKey } = renderUploadStatus({
    status: "imported",
  });
  act(() => result.current.watch(sourceID));
  await waitFor(() =>
    expect(client.getQueryState(activitiesKey)?.isInvalidated).toBe(true),
  );
});

it("keeps the saved activity list while a duplicate awaits permission", async () => {
  const { result, client, activitiesKey } = renderUploadStatus({
    status: "rejected_duplicate",
  });
  act(() => result.current.watch(sourceID));
  await waitFor(() =>
    expect({
      status: result.current.status.data?.status,
      invalidated: client.getQueryState(activitiesKey)?.isInvalidated,
    }).toEqual({ status: "rejected_duplicate", invalidated: false }),
  );
});

it("polls the explicit duplicate permission selected by the rider", async () => {
  const { result, fetchMock } = renderUploadStatus();
  performUploadAction(
    result,
    importSelectionFactory.build({ allowDuplicates: true }),
  );
  await waitFor(() =>
    expect(requestQuery(fetchMock, -1).get("allow_duplicates")).toBe("true"),
  );
});
