import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ListCard from "./ListCard";

test.each([
  ["Feature Flags", "Manage existing feature flags."],
  [
    "Integration events",
    "Strava deliveries received by Move. Accepted means queued for processing; it does not confirm a completed import.",
  ],
  [
    "Connected Strava users",
    "Disconnecting stops future synchronization and preserves saved activities.",
  ],
])(
  "%s keeps its explanation in an accessible help tooltip",
  (title, description) => {
    const html = renderToStaticMarkup(
      <ListCard title={title} description={description}>
        Grid
      </ListCard>,
    );
    expect(html).toContain(`<h2>${title}</h2>`);
    expect(html).toContain(`aria-label="About ${title}"`);
    expect(html).toContain(`data-tip="${description}"`);
    expect(html).toContain('data-icon="circle-question"');
    expect(html).not.toMatch(/<p[ >]/);
    expect(html).toContain("Grid");
  },
);

test("list titles without an explanation do not show a help button", () => {
  const html = renderToStaticMarkup(
    <ListCard title="Activities">Grid</ListCard>,
  );
  expect(html).toContain("Activities");
  expect(html).not.toContain("data-tip");
  expect(html).not.toContain("About Activities");
});
