"use client";
import { useState } from "react";
import { useActivityUpload } from "./useActivityUpload";
import { useUploadStatus } from "./useUploadStatus";

export function useUploadForm(owner: string) {
  const [file, setFile] = useState<File | null>(null);
  const processing = useUploadStatus(owner);
  const upload = useActivityUpload(owner, processing.watch);
  return {
    file,
    setFile,
    processing,
    upload,
    retry: () => {
      if (upload.data) processing.action.mutate(upload.data.source_id);
    },
  };
}
