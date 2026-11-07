import type { AdminActivity } from "@/lib/adminTypes";

export const adminActivityFixture: AdminActivity = {
  id: "activity-one",
  recording_id: "recording-one",
  title: "Morning ride",
  user_id: "00000000-0000-4000-8000-000000000001",
  user_name: "Rider",
  source: "file",
  source_id: "upload-one",
  format: "fit",
  sport: "cycling",
  started_at: "2026-01-05T19:05:00Z",
  created_at: "2026-01-05T19:05:00Z",
};
