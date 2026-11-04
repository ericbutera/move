import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ConnectStrava from "./ConnectStrava";
import ConnectedStrava from "./ConnectedStrava";

test("offers connect and disables duplicate launches while pending", () => {
  const available = renderToStaticMarkup(
    <ConnectStrava available pending={false} onConnect={() => undefined} />,
  );
  expect(available).toContain("Connect Strava");
  const pending = renderToStaticMarkup(
    <ConnectStrava available pending onConnect={() => undefined} />,
  );
  expect(pending).toContain("disabled");
  expect(pending).toContain("Opening Strava");
});
test("connected profile explains the 30-day import and retained activities", () => {
  const html = renderToStaticMarkup(
    <ConnectedStrava
      athleteID="123"
      pending={false}
      onDisconnect={() => undefined}
    />,
  );
  expect(html).toContain("Disconnect Strava");
  expect(html).toContain("30 days");
  expect(html).toContain("keeps your imported activities");
});
