"use client";
import { useState } from "react";
import { useActivityUpload } from "./useActivityUpload";
import { useUploadStatus } from "./useUploadStatus";

export function useUploadForm(userID: string) {
  const [file, setFile] = useState<File | null>(null);
  const processing = useUploadStatus(userID);
  const upload = useActivityUpload(userID, processing.watch);
  return {
    file,
    setFile,
    processing,
    upload,
    retry: () => {
      if (upload.data) processing.action.mutate(upload.data.file_id);
    },
  };
}
