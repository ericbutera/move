export type UploadOptions = {
  userID: string;
  apiURL: string;
  signal: AbortSignal;
  onProgress: (percentage: number) => void;
};
