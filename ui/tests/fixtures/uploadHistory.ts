import { Factory } from "fishery";
import type { ActivityImport } from "@/lib/uploads/importApi";
import { fileID } from "./uploads";

export const uploadHistoryFactory = Factory.define<ActivityImport>(() => ({
  id: fileID,
  file_id: fileID,
  filename: "ride.gpx",
  status: "processing",
  duplicates: [],
  error: "",
  created_at: "2026-10-30T12:00:00Z",
}));
