import userEvent from "@testing-library/user-event";
import ActivityList from "@/components/activities/ActivityList";
import UploadPanel from "@/components/uploads/UploadPanel";
import type { Activity, ImportResult } from "@/lib/activities/types";
import { authUserFactory } from "../fixtures/auth";
import { renderWithClient } from "./render";
import { mockActivityPages, mockImportRequests } from "./activities";

export function renderActivityList(pages: Activity[][]) {
  const fetchMock = mockActivityPages(pages);
  const owner = authUserFactory.build().id;
  return {
    ...renderWithClient(<ActivityList owner={owner} />),
    user: userEvent.setup(),
    fetchMock,
  };
}

export function renderUploadPanel(outcome: Partial<ImportResult> = {}) {
  const fetchMock = mockImportRequests(outcome);
  const owner = authUserFactory.build().id;
  return {
    ...renderWithClient(<UploadPanel owner={owner} />),
    user: userEvent.setup(),
    fetchMock,
  };
}
