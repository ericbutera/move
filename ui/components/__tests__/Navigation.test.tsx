import { screen } from "@testing-library/react";
import { expect, it } from "vitest";
import {
  availableDestinations,
  plannedDestinations,
} from "@/tests/fixtures/navigation";
import { renderNavigation } from "@/tests/helpers/navigation";

it.each(availableDestinations)(
  "links %s to its available page",
  (name, path) => {
    renderNavigation();
    expect(screen.getByRole("link", { name, hidden: true })).toHaveAttribute(
      "href",
      path,
    );
  },
);

it.each(plannedDestinations)("keeps the planned %s page disabled", (name) => {
  renderNavigation();
  expect(screen.getByRole("button", { name, hidden: true })).toBeDisabled();
});
