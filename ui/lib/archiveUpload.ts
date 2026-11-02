import type { components } from "./openapi";

type Provider = components["schemas"]["ArchiveStatus"]["provider"];
export type TransferOptions = {
  endpoint: string;
  owner: string;
  provider: Provider;
};

export function archiveFingerprint(file: File, options: TransferOptions) {
  return JSON.stringify([
    "move-archive",
    options.owner,
    options.provider,
    options.endpoint,
    file.name,
    file.size,
    file.lastModified,
  ]);
}

export function transferID(location: string, endpoint: string) {
  const base = new URL(endpoint);
  const target = new URL(location, base);
  const id = target.pathname.slice(base.pathname.length);
  if (
    target.origin !== base.origin ||
    !target.pathname.startsWith(base.pathname) ||
    !/^[\da-f-]{36}_[\da-f-]{36}$/.test(id)
  )
    throw new Error("Invalid archive upload URL");
  return id;
}

export function archiveUploadOptions(file: File, options: TransferOptions) {
  return {
    endpoint: options.endpoint,
    metadata: { filename: file.name, provider: options.provider },
    removeFingerprintOnSuccess: false,
    fingerprint: async () => archiveFingerprint(file, options),
  };
}
