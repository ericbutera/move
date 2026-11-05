import { expect } from "vitest";
export function expectMarkup(html: string, fragments: string[]) {
  for (const fragment of fragments) expect(html).toContain(fragment);
}
