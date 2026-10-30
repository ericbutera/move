import { expect, it, vi } from "vitest";
import {
  uploadRecording,
  uploadSourceId,
  validateRecording,
} from "./recordingUpload";
import { recordingFile } from "@/tests/fixtures/activities";
import {
  sourceID,
  uploadEndpoint,
  previousUploadFactory,
} from "@/tests/fixtures/uploads";
import { setupRecordingUpload, finishTusUpload } from "@/tests/helpers/uploads";
import { mockUploadRequest } from "@/tests/helpers/uploadRequests";

vi.mock("tus-js-client", () => ({ Upload: vi.fn() }));

it("returns the retained source ID when the upload finishes", async () => {
  const { current, started, file, options } = setupRecordingUpload();
  const completed = uploadRecording(file, options);
  await started;

  finishTusUpload(current());

  await expect(completed).resolves.toBe(sourceID);
});

it("bounds upload chunks and reports progress", async () => {
  const { current, started, file, options, progress } = setupRecordingUpload();
  const completed = uploadRecording(file, options);
  await started;

  expect(current().options.chunkSize).toBe(4 * 1024 * 1024);
  current().options.onProgress?.(5, 10);
  expect(progress).toHaveBeenCalledWith(50);
  finishTusUpload(current());
  await completed;
});

it("scopes resume keys to the owner", async () => {
  const { current, started, file, options } = setupRecordingUpload();
  const completed = uploadRecording(file, options);
  await started;

  expect(
    await current().options.fingerprint?.(file, current().options),
  ).toContain(options.owner);
  finishTusUpload(current());
  await completed;
});

it("authenticates upload requests and forwards trace context", async () => {
  const { current, started, file, options } = setupRecordingUpload();
  const { request, xhr, headers } = mockUploadRequest();
  vi.stubGlobal("__REQUEST_CONTEXT__", { traceparent: "test-trace" });
  const completed = uploadRecording(file, options);
  await started;

  await current().options.onBeforeRequest?.(request);

  expect(xhr.withCredentials).toBe(true);
  expect(headers.get("traceparent")).toBe("test-trace");
  finishTusUpload(current());
  await completed;
});

it("pauses an upload without deleting its retained source", async () => {
  const { current, started, file, options, controller } =
    setupRecordingUpload();
  const completed = uploadRecording(file, options);
  const rejected = expect(completed).rejects.toThrow("Upload paused");
  await started;

  controller.abort();

  await rejected;
  expect(current().abort).toHaveBeenCalledWith();
});

it("rejects an external resume location before sending credentials", () => {
  expect(() =>
    uploadSourceId(
      `https://other.example/uploads/${sourceID}`,
      uploadEndpoint(),
    ),
  ).toThrow("invalid upload location");
});

it.each([
  ["empty recording", recordingFile({ content: "" }), "nonempty"],
  ["archive", recordingFile({ name: "history.zip" }), "FIT, TCX or GPX"],
])("rejects an unsupported %s before uploading", (_kind, file, message) => {
  expect(() => validateRecording(file)).toThrow(message);
});

it("resumes a prior upload for the selected file", async () => {
  const previous = previousUploadFactory.build();
  const { current, started, file, options } = setupRecordingUpload([previous]);

  const completed = uploadRecording(file, options);
  await started;

  expect(current().resumeFromPreviousUpload).toHaveBeenCalledWith(previous);
  finishTusUpload(current());
  await completed;
});
