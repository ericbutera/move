import type { components } from "@/lib/openapi";
export const activityMapFixture: components["schemas"]["ActivityMap"] = {
  recording_id: "recording",
  recording_sha256: "sha",
  route: {
    status: "ready",
    simplified: false,
    parts: [
      {
        points: [
          { latitude: 40, longitude: -83 },
          { latitude: 41, longitude: -82 },
        ],
      },
    ],
  },
  segments: {
    status: "ready",
    overlays: [
      {
        id: "hill",
        title: "Test hill",
        effort_count: 2,
        sequence: 0,
        parts: [
          {
            points: [
              { latitude: 40, longitude: -83 },
              { latitude: 41, longitude: -82 },
            ],
          },
          {
            points: [
              { latitude: 42, longitude: -81 },
              { latitude: 43, longitude: -80 },
            ],
          },
        ],
      },
    ],
  },
  climbs: { status: "empty", overlays: [] },
};
