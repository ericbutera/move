import { Factory } from "fishery";
import type { components } from "@/lib/openapi";

export const problemFactory = Factory.define<
  components["schemas"]["ErrorModel"]
>(() => ({
  type: "about:blank",
  status: 422,
  title: "Unprocessable Entity",
  detail: "validation failed",
  errors: [{ location: "body.activity_file_id", message: "expected UUID" }],
}));
