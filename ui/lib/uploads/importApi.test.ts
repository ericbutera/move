import { expect, it } from "vitest";
import { submitImport, importStatus } from "./importApi";
import { mockImportRequests } from "@/tests/helpers/activities";
import { capturedRequest, requestQuery } from "@/tests/helpers/http";
import { appConfigFactory, importSelectionFactory } from "@/tests/fixtures";

it("submits and polls the same explicit duplicate permission", async () => {
  const fetchMock = mockImportRequests();
  const selection = importSelectionFactory.build({ allowDuplicates: true });
  const apiURL = appConfigFactory.build().API_URL;
  const signal = new AbortController().signal;

  await submitImport(apiURL, selection, signal);
  await importStatus(apiURL, selection, signal);

  expect(await capturedRequest(fetchMock).json()).toEqual({
    allow_duplicates: true,
  });
  expect(requestQuery(fetchMock, 1).get("allow_duplicates")).toBe("true");
  expect(fetchMock.mock.calls[0][1]?.credentials).toBe("include");
});
