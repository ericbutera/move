import { expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { renderDuplicateReview } from "@/tests/helpers/activityScreens";

it("submits duplicate permission after the rider explicitly approves it", async () => {
  const { user, onAllow } = renderDuplicateReview();
  await user.click(
    screen.getByRole("button", {
      name: "Import as a separate activity anyway",
    }),
  );
  expect(onAllow).toHaveBeenCalledOnce();
});
