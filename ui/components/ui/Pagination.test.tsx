import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import Pagination from "./Pagination";

test("shared numbered controls mark the current page and disable navigation during loading", () => {
  const html = renderToStaticMarkup(
    <Pagination
      page={2}
      cursor={{ knownPages: 3, hasNextPage: true }}
      disabled
      onPageChange={() => undefined}
    />,
  );
  expect(html).toContain('aria-label="Pagination"');
  expect(html).toContain('aria-current="page"');
  expect(html).toContain("fieldset disabled");
  expect(html).toContain('aria-label="1"');
  expect(html).toContain('aria-label="3"');
  expect(html).not.toContain("Last page");
});
