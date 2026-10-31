import { Factory } from "fishery";
import type { Progress } from "@/lib/bulk/api";

export const progressFactory = Factory.define<Progress>(({ sequence }) => ({
  id: `00000000-0000-4000-8000-${String(sequence).padStart(12, "0")}`,
  filename: "export.data",
  provider: "garmin",
  status: "completed",
  attempt_id: "accepted-attempt",
  error: "",
  inventoried: true,
  total: 1,
  processed: 1,
  imported: 1,
  duplicates: 0,
  failed: 0,
  created_at: "2026-10-31T12:00:00Z",
}));
export const fileFactory = Factory.define<File, { size?: number }>(
  ({ sequence, transientParams }) => {
    const file = new File(["export"], `export-${sequence}.data`, {
      type: "application/zip",
    });
    if (transientParams.size !== undefined)
      Object.defineProperty(file, "size", { value: transientParams.size });
    return file;
  },
);
