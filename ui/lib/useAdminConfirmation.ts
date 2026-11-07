"use client";

import { useState } from "react";

export function useAdminConfirmation(
  onConfirm: () => Promise<unknown>,
  onClose: () => void,
) {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<unknown>();
  async function confirm() {
    setPending(true);
    setError(undefined);
    try {
      await onConfirm();
      onClose();
    } catch (failure) {
      setError(failure);
    } finally {
      setPending(false);
    }
  }
  return { pending, error, confirm };
}
