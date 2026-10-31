import { Upload, type HttpRequest } from "tus-js-client";
import { headersWithBrowserRequestContext } from "../trace-context";

type Options = {
  owner: string;
  apiURL: string;
  path: string;
  metadata: Record<string, string>;
  fingerprintParts?: readonly string[];
  signal: AbortSignal;
  onProgress: (percentage: number) => void;
};
export function sourceId(location: string, endpoint: string) {
  const url = new URL(location, endpoint);
  const base = new URL(endpoint);
  const id = url.pathname.slice(base.pathname.length);
  if (
    url.origin !== base.origin ||
    !url.pathname.startsWith(base.pathname) ||
    !/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(
      id,
    ) ||
    url.search ||
    url.hash
  )
    throw new Error("The server returned an invalid upload location.");
  return id;
}
function authorize(request: HttpRequest, endpoint: string) {
  if (request.getURL() !== endpoint) sourceId(request.getURL(), endpoint);
  (request.getUnderlyingObject() as XMLHttpRequest).withCredentials = true;
  headersWithBrowserRequestContext().forEach((value, name) =>
    request.setHeader(name, value),
  );
}
function createTransfer(file: File, options: Options, endpoint: string) {
  return new Upload(file, {
    endpoint,
    chunkSize: 4 * 1024 ** 2,
    retryDelays: [0, 1000, 3000, 5000],
    metadata: options.metadata,
    removeFingerprintOnSuccess: false,
    fingerprint: async () =>
      JSON.stringify([
        options.owner,
        endpoint,
        ...(options.fingerprintParts ?? []),
        file.name,
        file.size,
        file.lastModified,
        file.type,
      ]),
    onBeforeRequest: (request) => authorize(request, endpoint),
    onProgress: (sent, total) =>
      options.onProgress(Math.round((sent * 100) / total)),
  });
}
export async function transferFile(
  file: File,
  options: Options,
): Promise<string> {
  const endpoint = new URL(
    `${options.apiURL.replace(/\/$/, "")}/${options.path}/`,
    window.location.origin,
  ).href;
  return runTransfer(
    createTransfer(file, options, endpoint),
    options.signal,
    endpoint,
  );
}
function runTransfer(
  upload: Upload,
  signal: AbortSignal,
  endpoint: string,
): Promise<string> {
  return new Promise((resolve, reject) => {
    const finish = (error?: Error) => {
      signal.removeEventListener("abort", abort);
      if (error) {
        reject(error);
        return;
      }
      try {
        resolve(sourceId(upload.url || "", endpoint));
      } catch (cause) {
        reject(cause);
      }
    };
    const abort = () => {
      void upload.abort().catch(reject);
      finish(
        new Error(
          "Transfer paused. Select the same file and provider to resume.",
        ),
      );
    };
    upload.options.onError = finish;
    upload.options.onSuccess = () => finish();
    signal.addEventListener("abort", abort, { once: true });
    void resume(upload, signal).catch(finish);
  });
}
async function resume(upload: Upload, signal: AbortSignal) {
  const previous = await upload.findPreviousUploads();
  if (signal.aborted) throw new Error("Transfer paused.");
  if (previous[0]) upload.resumeFromPreviousUpload(previous[0]);
  upload.start();
}
