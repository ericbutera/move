import { expect, it } from "vitest";
import { act, waitFor } from "@testing-library/react";
import { importCommandFactory } from "@/tests/fixtures/uploads";
import { renderUploadStatus } from "@/tests/helpers/activityHooks";

it("reads the servers processing decision", async () => {
  const { result } = renderUploadStatus();
  act(() => result.current.watch(importCommandFactory.build()));
  await waitFor(() =>
    expect(result.current.status.data?.status).toBe("processing"),
  );
});

it("refreshes saved activities after publication", async () => {
  const { result, client, activitiesKey } = renderUploadStatus({
    status: "imported",
  });
  act(() => result.current.watch(importCommandFactory.build()));
  await waitFor(() =>
    expect(client.getQueryState(activitiesKey)?.isInvalidated).toBe(true),
  );
});

it("keeps the saved activity list when a duplicate is ignored", async () => {
  const { result, client, activitiesKey } = renderUploadStatus({
    status: "ignored",
  });
  act(() => result.current.watch(importCommandFactory.build()));
  await waitFor(() =>
    expect({
      status: result.current.status.data?.status,
      invalidated: client.getQueryState(activitiesKey)?.isInvalidated,
    }).toEqual({ status: "ignored", invalidated: false }),
  );
});
