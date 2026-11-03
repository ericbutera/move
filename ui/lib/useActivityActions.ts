"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useActivityMutations } from "./useActivityMutations";
import { parseActivitySport } from "./activitySports";
import type { ActivityDetails, ActivityPatch } from "./activityEdit";

export function useActivityActions(activity: ActivityDetails) {
  const [editing, setEditing] = useState(false);
  const router = useRouter();
  const mutations = useActivityMutations(activity.id);
  function change(patch: ActivityPatch) {
    void mutations.save(patch).catch(() => undefined);
  }
  function changeSport(value: string) {
    const sport = parseActivitySport(value);
    if (sport) change({ sport });
  }
  function remove() {
    if (
      !globalThis.confirm(
        "Delete this activity? The activity will be removed from your activity list.",
      )
    )
      return;
    void mutations
      .deleteActivity()
      .then(() => router.push("/activities"))
      .catch(() => undefined);
  }
  return { editing, setEditing, mutations, change, changeSport, remove };
}
