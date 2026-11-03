"use client";

import { useState } from "react";
import { useSegmentMutations } from "./useSegmentMutations";
import type { Segment } from "./segments";

export function useSegmentEditor(segment: Segment, onClose: () => void) {
  const [title, setTitle] = useState(segment.title);
  const [mode, setMode] = useState(segment.mode);
  const mutations = useSegmentMutations(segment.id);
  const canSave =
    title.trim().length > 0 &&
    (title.trim() !== segment.title || mode !== segment.mode);
  function save() {
    if (canSave && !mutations.update.isPending)
      void mutations
        .save({ title: title.trim(), mode })
        .then(onClose)
        .catch(() => undefined);
  }
  return {
    title,
    setTitle,
    mode,
    setMode,
    canSave,
    save,
    pending: mutations.update.isPending,
    error: mutations.update.isError,
  };
}
