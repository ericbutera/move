import userEvent from "@testing-library/user-event";
import ActivityList from "@/components/activities/ActivityList";
import UploadPanel from "@/components/uploads/UploadPanel";
import type { Activity, ImportResult } from "@/lib/activities/types";
import { authUserFactory } from "../fixtures/auth";
import { renderWithClient } from "./render";
import { mockActivityPages, mockImportRequests } from "./activities";
import { mockPopoverDismissal } from "./browser";

export function renderActivityList(pages: Activity[][]) {
  const fetchMock = mockActivityPages(pages);
  const owner = authUserFactory.build().id;
  const rendered = renderWithClient(<ActivityList owner={owner} />);
  mockPopoverDismissal(
    rendered.getByRole("list", { name: "Activity types", hidden: true }),
  );
  return {
    ...rendered,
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
