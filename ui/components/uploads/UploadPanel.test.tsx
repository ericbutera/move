import { expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import { capturedRequest } from "@/tests/helpers/http";
import { preparedUploadPanel } from "@/tests/helpers/activityScreens";

vi.mock("@/lib/uploads/recordingUpload", () => ({ uploadRecording: vi.fn() }));

it("shows the servers saved publication after an upload", async () => {
  const { user } = await preparedUploadPanel({ status: "imported" });
  await user.click(screen.getByRole("button", { name: "Upload activity" }));
  expect(await screen.findByText("Activity imported.")).toBeVisible();
});

it("observes automatic publication without submitting another import", async () => {
  const { user, fetchMock } = await preparedUploadPanel({ status: "imported" });
  await user.click(screen.getByRole("button", { name: "Upload activity" }));
  await screen.findByText("Activity imported.");
  expect(
    fetchMock.mock.calls.every(
      ([input]) => (input as Request).method === "GET",
    ),
  ).toBe(true);
});

it("posts duplicate permission after the rider approves another activity", async () => {
  const { user, fetchMock } = await preparedUploadPanel({
    status: "rejected_duplicate",
  });
  await user.click(screen.getByRole("button", { name: "Upload activity" }));
  await user.click(
    await screen.findByRole("button", {
      name: "Import as a separate activity anyway",
    }),
  );
  expect(await capturedRequest(fetchMock, 1).json()).toEqual({
    allow_duplicates: true,
  });
});
