"use client";
import { useState } from "react";
import type { TransferResult } from "./segmentTransfer";
export function useSegmentTransferTask() {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");
  const [result, setResult] = useState<TransferResult>();
  async function run(action: () => Promise<void>) {
    setPending(true);
    setError("");
    setResult(undefined);
    try {
      await action();
    } catch (failure) {
      setError(failure instanceof Error ? failure.message : "Transfer failed");
    } finally {
      setPending(false);
    }
  }
  return { pending, error, result, setResult, run };
}
