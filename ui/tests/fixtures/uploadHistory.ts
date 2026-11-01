import { Factory } from "fishery";
import type { components } from "@/lib/openapi";
import type { ActivityImport } from "@/lib/uploads/importApi";
import { activityFileID } from "./uploads";

export const uploadHistoryFactory = Factory.define<ActivityImport>(() => ({
  id: activityFileID,
  activity_file_id: activityFileID,
  filename: "ride.gpx",
  status: "processing",
  duplicates: [],
  error: "",
  created_at: "2026-10-30T12:00:00Z",
}));

export const uploadHistoryPageFactory = Factory.define<
  components["schemas"]["PageActivityImport"]
>(() => ({
  data: uploadHistoryFactory.buildList(1),
  metadata: { page: 1, per_page: 20, total: 1, total_pages: 1 },
}));
