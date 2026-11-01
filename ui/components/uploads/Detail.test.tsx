import { expect, it, vi } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import {
  renderUploadDetail,
  renderUploadDetailStatus,
} from "@/tests/helpers/uploadHistory";
import { duplicateFactory } from "@/tests/fixtures/activities";

vi.mock("next/navigation", () => ({ useRouter: () => ({ push: vi.fn() }) }));

it("shows the saved import after the upload screen closes", async () => {
  renderUploadDetail({ status: "imported" });
  expect(await screen.findByText("Import complete.")).toBeVisible();
});

it("shows which saved activity caused an ignored duplicate", async () => {
  const duplicate = duplicateFactory.build();
  renderUploadDetail({ status: "ignored", duplicates: [duplicate] });
  expect(
    await screen.findByRole("link", { name: duplicate.title }),
  ).toHaveAttribute("href", "/activities#activity-" + duplicate.id);
});

it("refreshes the saved activities after an import", async () => {
  const { client, activitiesKey } = renderUploadDetailStatus({
    status: "imported",
  });
  await waitFor(() =>
    expect(client.getQueryState(activitiesKey)?.isInvalidated).toBe(true),
  );
});

it("keeps saved activities when a duplicate is ignored", async () => {
  const { result, client, activitiesKey } = renderUploadDetailStatus({
    status: "ignored",
  });
  await waitFor(() =>
    expect({
      status: result.current.query.data?.status,
      invalidated: client.getQueryState(activitiesKey)?.isInvalidated,
    }).toEqual({ status: "ignored", invalidated: false }),
  );
});

it("retries a failed attempt using its retained file", async () => {
  const { user, upload, fetchMock } = renderUploadDetail({ status: "failed" });
  await user.click(await screen.findByRole("button", { name: "Retry import" }));
  const request = fetchMock.mock.calls
    .map(([input]) => input as Request)
    .find((input) => input.method === "POST")!;
  expect(await request.json()).toEqual({
    activity_file_id: upload.activity_file_id,
  });
});

it("refreshes upload history after retrying a retained original", async () => {
  const { user, client, historyKey } = renderUploadDetail({ status: "failed" });
  await user.click(await screen.findByRole("button", { name: "Retry import" }));
  await waitFor(() =>
    expect(client.getQueryState(historyKey)?.isInvalidated).toBe(true),
  );
});
