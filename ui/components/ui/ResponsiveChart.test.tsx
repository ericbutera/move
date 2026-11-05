import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ResponsiveChart from "./ResponsiveChart";

test("charts can shrink within narrow mobile cards", () => {
  const html = renderToStaticMarkup(
    <ResponsiveChart>
      <div />
    </ResponsiveChart>,
  );
  expect(html).toContain("min-width:0");
});
