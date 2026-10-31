import { expect, it, vi } from "vitest";
import { uploadRecording } from "./recordingUpload";
import { sourceID, previousUploadFactory } from "@/tests/fixtures/uploads";
import {
  setupRecordingUpload,
  finishTusUpload,
  startedRecordingUpload,
} from "@/tests/helpers/uploads";

vi.mock("tus-js-client", () => ({ Upload: vi.fn() }));

it("returns the retained source when the upload completes", async () => {
  const { current, started, file, options } = setupRecordingUpload();
  const completed = uploadRecording(file, options);
  await started;
  finishTusUpload(current());
  await expect(completed).resolves.toBe(sourceID);
});

it("maps transferred bytes to a progress percentage", async () => {
  const { current, progress, finish } = await startedRecordingUpload();
  current().options.onProgress?.(5, 10);
  await finish();
  expect(progress).toHaveBeenCalledWith(50);
});

it("scopes upload resume keys to the owner", async () => {
  const { current, file, options, finish } = await startedRecordingUpload();
  const fingerprint = await current().options.fingerprint?.(
    file,
    current().options,
  );
  await finish();
  expect(fingerprint).toContain(options.owner);
});

it("resumes the selected files previous upload", async () => {
  const previous = previousUploadFactory.build();
  const { current, finish } = await startedRecordingUpload([previous]);
  await finish();
  expect(current().resumeFromPreviousUpload).toHaveBeenCalledWith(previous);
});
