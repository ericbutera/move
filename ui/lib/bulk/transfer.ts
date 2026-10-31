import { transferFile } from "../transfers/tus";
import type { Provider } from "./api";

export const MAX_ARCHIVE_SIZE = 2 * 1024 ** 3;
export function validateArchive(file: File) {
  if (!file.size || file.size > MAX_ARCHIVE_SIZE)
    throw new Error("Choose a nonempty Garmin or Strava export up to 2 GiB.");
}
type Options = {
  owner: string;
  apiURL: string;
  provider: Provider;
  signal: AbortSignal;
  onProgress: (percentage: number) => void;
};
export async function transfer(file: File, options: Options): Promise<string> {
  validateArchive(file);
  return transferFile(file, {
    ...options,
    path: "bulk-imports",
    fingerprintParts: [options.provider],
    metadata: { filename: file.name, provider: options.provider },
  });
}
