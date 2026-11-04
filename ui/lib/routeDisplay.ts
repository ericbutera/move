import type { components } from "./openapi";

export function routeDisplayMessage(route: components["schemas"]["Route"]) {
  if (route.status === "unavailable") {
    return route.unavailable_reason === "part_limit"
      ? "This route has too many separate sections to display. The original recording is retained."
      : "This route is too detailed to display. The original recording is retained.";
  }
  if (route.status === "empty") return "No route was recorded.";
  return route.simplified ? "Showing a simplified route." : "";
}
