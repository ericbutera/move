import { uploadRecording } from "@/lib/uploads/recordingUpload";
import { vi } from "vitest";
import { Upload, type HttpResponse } from "tus-js-client";
import { recordingFile } from "../fixtures/activities";
import { authUserFactory } from "../fixtures/auth";
import { appConfigFactory } from "../fixtures/config";
import { uploadURL } from "../fixtures/uploads";
import { deferred } from "./async";

export function mockTusUpload(
  previous: Awaited<ReturnType<Upload["findPreviousUploads"]>> = [],
) {
  let current: Upload;
  const started = deferred<void>();
  vi.mocked(Upload).mockImplementation(function (file, options) {
    current = {
      file,
      options,
      url: uploadURL(),
      start: vi.fn(() => started.resolve()),
      abort: vi.fn().mockResolvedValue(undefined),
      findPreviousUploads: vi.fn().mockResolvedValue(previous),
      resumeFromPreviousUpload: vi.fn(),
    };
    return current;
  });
  return { current: () => current, started: started.promise };
}

export function finishTusUpload(upload: Upload) {
  const response: HttpResponse = {
    getStatus: () => 204,
    getHeader: () => undefined,
    getBody: () => "",
    getUnderlyingObject: () => null,
  };
  upload.options.onSuccess?.({ lastResponse: response });
}

export function setupRecordingUpload(
  previous: Awaited<ReturnType<Upload["findPreviousUploads"]>> = [],
) {
  const upload = mockTusUpload(previous);
  const controller = new AbortController();
  const progress = vi.fn();
  const file = recordingFile();
  const options = {
    userID: authUserFactory.build().id,
    apiURL: appConfigFactory.build().API_URL,
    signal: controller.signal,
    onProgress: progress,
  };
  return { ...upload, controller, progress, file, options };
}

export async function startedRecordingUpload(
  previous: Awaited<ReturnType<Upload["findPreviousUploads"]>> = [],
) {
  const setup = setupRecordingUpload(previous);
  const completed = uploadRecording(setup.file, setup.options);
  await setup.started;
  return {
    ...setup,
    finish: async () => {
      finishTusUpload(setup.current());
      await completed;
    },
  };
}
