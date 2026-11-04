import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import ArchiveRecoveryGuidance from "./ArchiveRecoveryGuidance";

test.each(["failed", "cancelled"] as const)(
  "%s imports explain unfinished history and an explicit rerun",
  (status) => {
    const html = renderToStaticMarkup(
      <ArchiveRecoveryGuidance status={status} />,
    );
    expect(html).toContain("Fitness and achievements may be incomplete");
    expect(html).toContain("Already saved activities are reused");
    expect(html).toContain("once after the batch settles");
  },
);

test("stopped and expired runs do not imply complete counts", () => {
  expect(
    renderToStaticMarkup(<ArchiveRecoveryGuidance status="cancelled" />),
  ).toContain("no complete file count");
  expect(
    renderToStaticMarkup(<ArchiveRecoveryGuidance status="retained" />),
  ).toContain("Previous run details are no longer available");
  expect(
    renderToStaticMarkup(<ArchiveRecoveryGuidance status="running" />),
  ).toBe("");
});

test.each(["completed", "partial"] as const)(
  "%s imports distinguish retry from recalculation",
  (status) => {
    const html = renderToStaticMarkup(
      <ArchiveRecoveryGuidance status={status} />,
    );
    expect(html).toContain("Already saved activities are reused");
    expect(html).toContain(
      "recalculate a saved activity from its original file",
    );
    expect(html).not.toContain("may be incomplete");
  },
);
