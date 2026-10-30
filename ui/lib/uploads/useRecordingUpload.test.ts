import { expect, it, vi } from "vitest";
import { act, waitFor } from "@testing-library/react";
import { uploadRecording } from "./recordingUpload";
import { recordingFile } from "@/tests/fixtures/activities";
import { sourceID } from "@/tests/fixtures/uploads";
import { renderRecordingUpload } from "@/tests/helpers/recordingHooks";
import { deferred } from "@/tests/helpers/async";

vi.mock("./recordingUpload", () => ({ uploadRecording: vi.fn() }));

it("passes the completed source to the caller", async () => {
  vi.mocked(uploadRecording).mockResolvedValue(sourceID);
  const { result, onUploaded } = renderRecordingUpload();

  act(() => result.current.mutate(recordingFile()));

  await waitFor(() => expect(onUploaded).toHaveBeenCalledWith(sourceID));
});

it("does not submit an upload after the owner screen unmounts", async () => {
  const pending = deferred<string>();
  vi.mocked(uploadRecording).mockReturnValue(pending.promise);
  const { result, onUploaded, unmount } = renderRecordingUpload();
  act(() => result.current.mutate(recordingFile()));
  await waitFor(() => expect(uploadRecording).toHaveBeenCalled());

  unmount();
  await act(async () => pending.resolve(sourceID));

  expect(onUploaded).not.toHaveBeenCalled();
});
