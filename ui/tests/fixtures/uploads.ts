import { Factory } from "fishery";
import type { ImportCommand } from "@/lib/activities/types";

export const activityFileID = "00000000-0000-4000-8000-000000000002";
export const importCommandFactory = Factory.define<ImportCommand>(
  ({ sequence }) => ({
    id: `00000000-0000-4000-8000-${String(sequence).padStart(12, "0")}`,
    user_id: "00000000-0000-4000-8000-000000000010",
    activity_file_id: activityFileID,
  }),
);
