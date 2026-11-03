"use client";

import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useInvalidateActivityAnalyses } from "./useInvalidateActivityAnalyses";
import { useApi } from "./useApi";
import { segmentFileError } from "./segments";
import { fileUploadRequest } from "./fileUpload";

export function useSegmentUpload(onUploaded: () => void) {
  const api = useApi();
  const invalidateAnalyses = useInvalidateActivityAnalyses();
  const cache = useQueryClient();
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
      await invalidateAnalyses();
      await cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/segments").queryKey,
      });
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
