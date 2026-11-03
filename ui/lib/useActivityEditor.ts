"use client";

import { useState } from "react";
import {
  activityDraft,
  activityPatch,
  type ActivityDetails,
  type ChangeActivityDraft,
} from "./activityEdit";
import { useActivityMutations } from "./useActivityMutations";

export function useActivityEditor(
  activity: ActivityDetails,
  onClose: () => void,
) {
  const [initial] = useState(() => activityDraft(activity));
  const [draft, setDraft] = useState(initial);
  const mutations = useActivityMutations(activity.id);
  const patch = activityPatch(initial, draft);
  const canSave =
    draft.title.trim().length > 0 && Object.keys(patch).length > 0;
  const change: ChangeActivityDraft = (field, value) => {
    setDraft((current) => ({ ...current, [field]: value }));
  };
  function save() {
    if (canSave && !mutations.update.isPending)
      void mutations
        .save(patch)
        .then(onClose)
        .catch(() => undefined);
  }
  return {
    draft,
    change,
    save,
    canSave,
    pending: mutations.update.isPending,
    error: mutations.update.isError,
  };
}
