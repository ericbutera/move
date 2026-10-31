import { Factory } from "fishery";
import type { Upload } from "@/lib/uploads/historyApi";
import { fileID } from "./uploads";

export const uploadHistoryFactory = Factory.define<Upload>(() => ({
  id: fileID,
  file_id: fileID,
  filename: "ride.gpx",
  status: "processing",
  duplicates: [],
  error: "",
  created_at: "2026-10-30T12:00:00Z",
}));
