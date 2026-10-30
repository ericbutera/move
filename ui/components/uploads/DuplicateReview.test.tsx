import { expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import DuplicateReview from "./DuplicateReview";
import { renderWithClient } from "@/tests/helpers/render";
import {
  duplicateFactory,
  importResultFactory,
} from "@/tests/fixtures/activities";

it("shows the matching activity and requires explicit permission", async () => {
  const user = userEvent.setup();
  const match = duplicateFactory.build();
  const result = importResultFactory.build({
    status: "rejected_duplicate",
    duplicates: [match],
  });
  const onAllow = vi.fn();
  renderWithClient(<DuplicateReview result={result} onAllow={onAllow} />);
  expect(screen.getByText(match.title)).toBeVisible();
  expect(screen.getByText(match.reason)).toBeVisible();
  expect(onAllow).not.toHaveBeenCalled();

  await user.click(
    screen.getByRole("button", {
      name: "Import as a separate activity anyway",
    }),
  );

  expect(onAllow).toHaveBeenCalledOnce();
});
