"use client";

import { useEffect, useRef, useState } from "react";
import { ArchiveTransfer, type TransferOptions } from "./archiveTransfer";

function useTransferState() {
  const [sending, setSending] = useState(false);
  const [progress, setProgress] = useState(0);
  const [error, setError] = useState("");
  return {
    sending,
    progress,
    error,
    advance: setProgress,
    begin: () => {
      setSending(true);
      setError("");
      setProgress(0);
    },
    stop: () => setSending(false),
    fail: (failure: Error) => {
      setSending(false);
      setError(failure.message);
    },
  };
}

export function useArchiveTransfer(
  onComplete: (transfer: ArchiveTransfer) => Promise<unknown>,
) {
  const active = useRef<ArchiveTransfer | null>(null);
  const state = useTransferState();
  useEffect(
    () => () => {
      void active.current?.pause().catch(() => undefined);
    },
    [],
  );
  const start = (file: File, options: TransferOptions) => {
    state.begin();
    const transfer = new ArchiveTransfer(file, options, {
      progress: state.advance,
      error: state.fail,
      complete: () => {
        state.stop();
        void onComplete(transfer).catch(state.fail);
      },
    });
    active.current = transfer;
    void transfer.start().catch(state.fail);
  };
  return {
    sending: state.sending,
    progress: state.progress,
    error: state.error,
    start,
    pause: () => {
      void active.current?.pause().then(state.stop).catch(state.fail);
    },
  };
}
