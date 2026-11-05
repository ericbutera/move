import { expect, test } from "vitest";
import type { StyleSpecification } from "maplibre-gl";
import { roadShieldStyle } from "./roadShieldStyle";
test("guards missing road references without changing other style rules", () => {
  const style: StyleSpecification = {
    version: 8,
    sources: {},
    layers: [
      {
        id: "shield",
        type: "symbol",
        source: "tiles",
        "source-layer": "transportation_name",
        filter: [
          "all",
          ["<=", ["get", "ref_length"], 6],
          ["==", ["get", "network"], "us-interstate"],
        ],
      },
    ],
  };
  const safe = roadShieldStyle(style);
  expect(safe.layers[0]).toMatchObject({
    filter: [
      "all",
      ["<=", ["coalesce", ["get", "ref_length"], Number.MAX_SAFE_INTEGER], 6],
      ["==", ["get", "network"], "us-interstate"],
    ],
  });
  expect(style.layers[0]).toMatchObject({
    filter: [
      "all",
      ["<=", ["get", "ref_length"], 6],
      ["==", ["get", "network"], "us-interstate"],
    ],
  });
});
