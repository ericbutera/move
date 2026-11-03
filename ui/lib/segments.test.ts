import { expect, test } from "vitest";
import { MAX_SEGMENT_BYTES, segmentFileError } from "./segments";

test("segment uploads accept GPX and TCX and reject empty, unsupported or oversized files", () => {
  for (const name of ["connector.gpx", "connector.TCX"])
    expect(segmentFileError(new File(["route"], name))).toBeNull();
  expect(segmentFileError(new File(["route"], "ride.fit"))).toContain(
    "GPX or TCX",
  );
  expect(segmentFileError(new File([], "connector.gpx"))).toContain("empty");
  expect(
    segmentFileError(
      new File([new Uint8Array(MAX_SEGMENT_BYTES + 1)], "large.gpx"),
    ),
  ).toContain("5 MiB");
});
