import { Upload, type HttpRequest } from "tus-js-client";
import { headersWithBrowserRequestContext } from "../trace-context";

export const MAX_RECORDING_SIZE = 128 * 1024 * 1024;
const CHUNK_SIZE = 4 * 1024 * 1024;
const SOURCE_ID =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export function validateRecording(file: File) {
  if (!/\.(fit|tcx|gpx)$/i.test(file.name))
    throw new Error("Choose a FIT, TCX or GPX recording.");
  if (!file.size || file.size > MAX_RECORDING_SIZE)
    throw new Error("Choose a nonempty recording up to 128 MiB.");
}

export function uploadSourceId(uploadURL: string, endpoint: string) {
  const url = new URL(uploadURL, endpoint);
  const base = new URL(endpoint);
  const id = url.pathname.slice(base.pathname.length);
  if (
    url.origin !== base.origin ||
    !url.pathname.startsWith(base.pathname) ||
    !SOURCE_ID.test(id) ||
    url.search ||
    url.hash
  ) {
    throw new Error("The server returned an invalid upload location.");
  }
  return id;
}

function authorizeUpload(request: HttpRequest, endpoint: string) {
  if (request.getURL() !== endpoint) uploadSourceId(request.getURL(), endpoint);
  const xhr = request.getUnderlyingObject() as XMLHttpRequest;
  xhr.withCredentials = true;
  headersWithBrowserRequestContext().forEach((value, name) =>
    request.setHeader(name, value),
  );
}

type UploadOptions = {
  userID: string;
  apiURL: string;
  signal: AbortSignal;
  onProgress: (percentage: number) => void;
};
type ResolvedOptions = UploadOptions & { endpoint: string };

function recordingOptions(file: File, options: ResolvedOptions) {
  return {
    endpoint: options.endpoint,
    chunkSize: CHUNK_SIZE,
    retryDelays: [0, 1000, 3000, 5000],
    metadata: { filename: file.name },
    removeFingerprintOnSuccess: false,
    fingerprint: async () =>
      JSON.stringify([
        options.userID,
        options.endpoint,
        file.name,
        file.size,
        file.lastModified,
        file.type,
      ]),
    onBeforeRequest: (request: HttpRequest) =>
      authorizeUpload(request, options.endpoint),
    onProgress: (sent: number, total: number) =>
      options.onProgress(Math.round((sent * 100) / total)),
  };
}

export async function uploadRecording(
  file: File,
  options: UploadOptions,
): Promise<string> {
  validateRecording(file);
  const endpoint = new URL(
    `${options.apiURL.replace(/\/$/, "")}/uploads/`,
    window.location.origin,
  ).href;
  return runUpload(file, { ...options, endpoint });
}

function runUpload(file: File, options: ResolvedOptions): Promise<string> {
  return new Promise((resolve, reject) => {
    const upload = new Upload(file, recordingOptions(file, options));
    const finish = (error?: Error) => {
      options.signal.removeEventListener("abort", abort);
      if (error) {
        reject(error);
        return;
      }
      try {
        resolve(uploadSourceId(upload.url || "", options.endpoint));
      } catch (cause) {
        reject(cause);
      }
    };
    const abort = () => {
      void upload.abort().catch(reject);
      finish(new Error("Upload paused. Select the same file to resume."));
    };
    upload.options.onError = finish;
    upload.options.onSuccess = () => finish();
    options.signal.addEventListener("abort", abort, { once: true });
    void resumeRecording(upload, options.signal).catch(finish);
  });
}

async function resumeRecording(upload: Upload, signal: AbortSignal) {
  const previous = await upload.findPreviousUploads();
  if (signal.aborted) throw new Error("Upload paused.");
  if (previous[0]) upload.resumeFromPreviousUpload(previous[0]);
  upload.start();
}
