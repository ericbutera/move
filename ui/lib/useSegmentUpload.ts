"use client";

import toast from "react-hot-toast";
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
  const error = file ? segmentFileError(file) : null;
  async function upload() {
    if (!file || error || mutation.isPending) return;
    try {
      const saved = await mutation.mutateAsync(fileUploadRequest(file));
      toast.success(`Saved ${saved.title}.`);
      setFile(null);
      setInputKey((current) => current + 1);
      onUploaded();
      await invalidate();
    } catch {
      /* The shared mutation handler flashes the API error. */
    }
  }
  function chooseFile(selected: File | null) {
    setFile(selected);
    mutation.reset();
  }
  return { inputKey, file, chooseFile, error, mutation, upload };
}
