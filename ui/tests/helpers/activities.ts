import { importCommandFactory } from "../fixtures/uploads";
import { vi } from "vitest";
import type { Activity, ImportResult } from "@/lib/activities/types";
import {
  activityPageFactory,
  importResultFactory,
} from "../fixtures/activities";

export function mockActivityPages(pages: Activity[][]) {
  const fetchMock = vi.fn<typeof fetch>().mockImplementation(async (input) => {
    const url = new URL((input as Request).url);
    const index = Number(
      url.searchParams.get("cursor")?.replace("page-", "") || 0,
    );
    return Response.json(
      activityPageFactory.build({
        items: pages[index] || [],
        next_cursor: index < pages.length - 1 ? `page-${index + 1}` : "",
      }),
    );
  });
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

export function mockImportRequests(result: Partial<ImportResult> = {}) {
  const fetchMock = vi.fn<typeof fetch>().mockImplementation(async (input) => {
    const request = input as Request;
    if (request.method === "POST")
      return Response.json(importCommandFactory.build());
    return Response.json(importResultFactory.build(result));
  });
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}
