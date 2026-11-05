"use client";

import { useState } from "react";
import { useInvalidateSegment } from "./useInvalidateSegment";
import { useApi } from "./useApi";
import { segmentFileError } from "./segments";
import { fileUploadRequest } from "./fileUpload";

export function useSegmentUpload(onUploaded: () => void) {
  const api = useApi();
  const invalidate = useInvalidateSegment();
  const mutation = api.useMutation("post", "/segments");
  const [inputKey, setInputKey] = useState(0);
  const [file, setFile] = useState<File | null>(null);
  const [message, setMessage] = useState("");
  const error = file ? segmentFileError(file) : null;
  async function upload() {
    if (!file || error || mutation.isPending) return;
    setMessage("");
    try {
      const saved = await mutation.mutateAsync(fileUploadRequest(file));
      setMessage(`Saved ${saved.title}.`);
      setFile(null);
      setInputKey((current) => current + 1);
      onUploaded();
      await invalidate();
    } catch {
      /* The mutation error is rendered beside the upload control. */
    }
  }
  function chooseFile(selected: File | null) {
    setFile(selected);
    setMessage("");
    mutation.reset();
  }
  return { inputKey, file, chooseFile, message, error, mutation, upload };
}
