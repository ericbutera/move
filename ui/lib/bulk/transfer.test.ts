import { expect, it } from "vitest";
import { validateArchive } from "./transfer";
import { fileFactory } from "@/tests/fixtures/bulk/data";

it.each([1, 2 * 1024 ** 3])(
  "accepts a complete archive independent of its filename: %i bytes",
  (size) => {
    const file = fileFactory.build({}, { transient: { size } });
    expect(() => validateArchive(file)).not.toThrow();
  },
);
it.each([0, 2 * 1024 ** 3 + 1])(
  "rejects an empty or oversized archive: %i bytes",
  (size) => {
    const file = fileFactory.build({}, { transient: { size } });
    expect(() => validateArchive(file)).toThrow("up to 2 GiB");
  },
);
