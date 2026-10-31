import { expect, it } from "vitest";
import { submitImport, importStatus } from "./importApi";
import { importRequestFixture } from "@/tests/helpers/recordingHooks";
import { capturedRequest, requestQuery } from "@/tests/helpers/http";

it("submits the riders explicit duplicate permission", async () => {
  const { fetchMock, selection, apiURL, signal } = importRequestFixture();
  await submitImport(apiURL, selection, signal);
  expect(await capturedRequest(fetchMock).json()).toEqual({
    allow_duplicates: true,
  });
});

it("polls the selected duplicate decision", async () => {
  const { fetchMock, selection, apiURL, signal } = importRequestFixture();
  await importStatus(apiURL, selection, signal);
  expect(requestQuery(fetchMock).get("allow_duplicates")).toBe("true");
});
