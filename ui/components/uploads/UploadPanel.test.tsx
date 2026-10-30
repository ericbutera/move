import { expect, it, vi } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import { uploadRecording } from "@/lib/uploads/recordingUpload";
import { recordingFile } from "@/tests/fixtures/activities";
import { sourceID } from "@/tests/fixtures/uploads";
import { capturedRequest } from "@/tests/helpers/http";
import { renderUploadPanel } from "@/tests/helpers/activityScreens";

vi.mock("@/lib/uploads/recordingUpload", () => ({ uploadRecording: vi.fn() }));

it("uploads and observes server publication without an import POST", async () => {
  vi.mocked(uploadRecording).mockResolvedValue(sourceID);
  const { user, fetchMock } = renderUploadPanel({ status: "imported" });

  await user.upload(screen.getByLabelText("Recording file"), recordingFile());
  await user.click(screen.getByRole("button", { name: "Upload recording" }));

  expect(await screen.findByText("Activity imported.")).toBeVisible();
  expect(
    fetchMock.mock.calls.every(
      ([input]) => (input as Request).method === "GET",
    ),
  ).toBe(true);
  await user.click(
    screen.getByRole("button", { name: "Upload another recording" }),
  );
  await waitFor(() =>
    expect(screen.getByLabelText("Recording file")).toBeEnabled(),
  );
  expect(screen.queryByText("Activity imported.")).not.toBeInTheDocument();
});

it("posts duplicate permission only after the rider approves it", async () => {
  vi.mocked(uploadRecording).mockResolvedValue(sourceID);
  const { user, fetchMock } = renderUploadPanel({
    status: "rejected_duplicate",
  });
  await user.upload(screen.getByLabelText("Recording file"), recordingFile());
  await user.click(screen.getByRole("button", { name: "Upload recording" }));
  const approve = await screen.findByRole("button", {
    name: "Import as a separate activity anyway",
  });
  expect(fetchMock).toHaveBeenCalledTimes(1);

  await user.click(approve);

  expect(capturedRequest(fetchMock, 1).method).toBe("POST");
  expect(await capturedRequest(fetchMock, 1).json()).toEqual({
    allow_duplicates: true,
  });
});
