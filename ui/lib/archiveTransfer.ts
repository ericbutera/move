import { Upload, defaultOptions, type HttpRequest } from "tus-js-client";
import { headersWithBrowserRequestContext } from "./trace-context";
import {
  archiveFingerprint,
  transferID,
  type TransferOptions,
} from "./archiveUpload";
export type { TransferOptions } from "./archiveUpload";

type Events = {
  progress: (percent: number) => void;
  complete: () => void;
  error: (error: Error) => void;
};

function prepareRequest(request: HttpRequest) {
  const xhr = request.getUnderlyingObject() as XMLHttpRequest;
  xhr.withCredentials = true;
  headersWithBrowserRequestContext().forEach((value, key) =>
    request.setHeader(key, value),
  );
}

// tus owns byte offsets/retries and persists upload URLs in its browser URL store.
// Keep the fingerprint until the import API acknowledges retention and enqueue.
export class ArchiveTransfer {
  private readonly upload: Upload;
  private readonly options: TransferOptions;
  constructor(file: File, options: TransferOptions, events: Events) {
    this.options = options;
    this.upload = new Upload(file, {
      endpoint: options.endpoint,
      metadata: { filename: file.name, provider: options.provider },
      chunkSize: 8 * 1024 * 1024,
      retryDelays: [0, 1000, 3000, 5000, 10000],
      removeFingerprintOnSuccess: false,
      fingerprint: async () => archiveFingerprint(file, options),
      onBeforeRequest: prepareRequest,
      onProgress: (sent, total) =>
        events.progress(total > 0 ? Math.floor((sent / total) * 100) : 0),
      onSuccess: events.complete,
      onError: events.error,
    });
  }

  get id() {
    return transferID(this.upload.url ?? "", this.options.endpoint);
  }

  async start() {
    const previous = await this.upload.findPreviousUploads();
    const resumable = previous.find((item) => this.matches(item.uploadUrl));
    if (resumable) this.upload.resumeFromPreviousUpload(resumable);
    this.upload.start();
  }

  pause() {
    return this.upload.abort(false);
  }

  async release() {
    const location = this.upload.url;
    if (!location) return;
    await Upload.terminate(location, {
      onBeforeRequest: prepareRequest,
      retryDelays: [0, 1000, 3000],
    });
    const saved = await this.upload.findPreviousUploads();
    await Promise.all(
      saved
        .filter((item) => item.uploadUrl === location)
        .map((item) =>
          defaultOptions.urlStorage.removeUpload(item.urlStorageKey),
        ),
    );
  }

  private matches(location: string | null) {
    if (!location) return false;
    try {
      transferID(location, this.options.endpoint);
      return true;
    } catch {
      return false;
    }
  }
}
