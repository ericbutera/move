"use client";

import { useState } from "react";
import { useSegmentMutations } from "./useSegmentMutations";
import type { Segment } from "./segments";

export function useSegmentEditor(segment: Segment, onClose: () => void) {
  const [title, setTitle] = useState(segment.title);
  const mutations = useSegmentMutations(segment.id);
  const canSave = title.trim().length > 0 && title.trim() !== segment.title;
  function save() {
    if (canSave && !mutations.update.isPending)
      void mutations
        .save({ title: title.trim() })
        .then(onClose)
        .catch(() => undefined);
  }
  return {
    title,
    setTitle,
    canSave,
    save,
    pending: mutations.update.isPending,
  };
}
