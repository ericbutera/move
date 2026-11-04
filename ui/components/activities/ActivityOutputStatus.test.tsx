import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityOutputStatus from "./ActivityOutputStatus";

test.each([
  ["pending", "Preparing climb analysis"],
  ["unavailable", "Climb analysis is unavailable"],
  ["failed", "Climb analysis could not be completed"],
] as const)(
  "%s does not render a completed empty result",
  (status, message) => {
    const html = renderToStaticMarkup(
      <ActivityOutputStatus status={status} label="Climb analysis">
        No climbs
      </ActivityOutputStatus>,
    );
    expect(html).toContain(message);
    expect(html).not.toContain("No climbs");
  },
);

test.each(["ready", "empty"] as const)(
  "%s renders the saved result",
  (status) => {
    expect(
      renderToStaticMarkup(
        <ActivityOutputStatus status={status} label="Climb analysis">
          Saved result
        </ActivityOutputStatus>,
      ),
    ).toBe("Saved result");
  },
);
