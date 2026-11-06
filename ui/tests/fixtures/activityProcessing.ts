import { ACTIVITY_PROCESSING_CHOICES } from "@/lib/activityProcessing";
import type { ActivityRebuildControls } from "@/lib/useActivityRebuild";
export function activityProcessingControls(
  busy = false,
): ActivityRebuildControls {
  return {
    busy,
    choices: ACTIVITY_PROCESSING_CHOICES,
    queue: () => Promise.resolve(),
  };
}
