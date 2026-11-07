"use client";

import { useState } from "react";
import toast from "react-hot-toast";
import { useApi } from "./useApi";
import { useInvalidateAdmin } from "./useInvalidateAdmin";
import type { AdminUser } from "./adminTypes";

export function useAdminUserEditor(user: AdminUser, onClose: () => void) {
  const api = useApi();
  const invalidate = useInvalidateAdmin();
  const mutation = api.useMutation("patch", "/admin/users/{id}");
  const [isAdmin, setAdmin] = useState(user.is_admin);
  const [disabled, setDisabled] = useState(user.disabled);
  const [error, setError] = useState<unknown>();
  async function save() {
    try {
      await mutation.mutateAsync({
        params: { path: { id: user.id } },
        body: { is_admin: isAdmin, disabled },
      });
      await invalidate();
      toast.success("User access saved.");
      onClose();
    } catch (failure) {
      setError(failure);
    }
  }
  return {
    isAdmin,
    setAdmin,
    disabled,
    setDisabled,
    error,
    pending: mutation.isPending,
    canSave: isAdmin !== user.is_admin || disabled !== user.disabled,
    save,
  };
}
