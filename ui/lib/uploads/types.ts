export type UploadOptions = {
  owner: string;
  apiURL: string;
  signal: AbortSignal;
  onProgress: (percentage: number) => void;
};
