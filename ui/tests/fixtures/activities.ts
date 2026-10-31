import { Factory } from "fishery";
import type { components } from "@/lib/openapi";
import type { Activity, ImportResult } from "@/lib/activities/types";

export const activityFactory = Factory.define<Activity>(({ sequence }) => ({
  id: `00000000-0000-4000-8000-${String(sequence).padStart(12, "0")}`,
  title: `Trail ride ${sequence}`,
  start: "2026-10-30T07:30:00Z",
  location: "Brevard, North Carolina",
  type: "mountain_bike",
}));

export const importResultFactory = Factory.define<ImportResult>(() => ({
  status: "processing",
  duplicates: [],
}));

type ActivityFileOptions = FilePropertyBag & {
  name?: string;
  content?: string;
};
export function activityFile({
  name = "ride.fit",
  content = "synthetic activity",
  ...options
}: ActivityFileOptions = {}) {
  return new File([content], name, { lastModified: 123, ...options });
}

export const activityPageFactory = Factory.define<
  components["schemas"]["CursorPageActivity"]
>(() => ({
  items: activityFactory.buildList(1),
  next_cursor: "",
}));

export const duplicateFactory = Factory.define<
  components["schemas"]["Duplicate"]
>(() => ({
  ...activityFactory.build(),
  reason: "The activity overlaps this activity.",
}));
