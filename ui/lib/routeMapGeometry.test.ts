import { expect, test } from "vitest";
import { routeMapBounds, routeMapSource } from "./routeMapGeometry";

const route = {
  parts: [
    {
      points: [
        { longitude: -82, latitude: 35 },
        { longitude: -81.9, latitude: 35.1 },
      ],
    },
    {
      points: [
        { longitude: -81, latitude: 36 },
        { longitude: -80.9, latitude: 36.1 },
      ],
    },
  ],
};

test("interactive maps preserve disconnected route parts instead of joining gaps", () => {
  expect(routeMapSource(route)).toMatchObject({
    data: {
      features: [
        {
          geometry: {
            type: "LineString",
            coordinates: [
              [-82, 35],
              [-81.9, 35.1],
            ],
          },
        },
        {
          geometry: {
            type: "LineString",
            coordinates: [
              [-81, 36],
              [-80.9, 36.1],
            ],
          },
        },
      ],
    },
  });
  expect(routeMapBounds(route)).toEqual([
    [-82, 35],
    [-80.9, 36.1],
  ]);
  expect(routeMapBounds({ parts: [] })).toBeUndefined();
});
