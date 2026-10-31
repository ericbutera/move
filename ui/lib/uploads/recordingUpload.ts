import { transferFile } from "../transfers/tus";
export { sourceId as uploadSourceId } from "../transfers/tus";

export const MAX_RECORDING_SIZE = 128 * 1024 * 1024;
export function validateRecording(file: File) {
  if (!/\.(fit|tcx|gpx)$/i.test(file.name))
    throw new Error("Choose a FIT, TCX or GPX recording.");
  if (!file.size || file.size > MAX_RECORDING_SIZE)
    throw new Error("Choose a nonempty recording up to 128 MiB.");
}
type UploadOptions = {
  owner: string;
  apiURL: string;
  signal: AbortSignal;
  onProgress: (percentage: number) => void;
};
export async function uploadRecording(
  file: File,
  options: UploadOptions,
): Promise<string> {
  validateRecording(file);
  return transferFile(file, {
    ...options,
    path: "uploads",
    metadata: { filename: file.name },
  });
}
