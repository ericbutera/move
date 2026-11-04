import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import UnitPreferencesCard from "./UnitPreferencesCard";
import UnitPreferencesProvider from "../UnitPreferencesProvider";

vi.mock("@/lib/useUnitPreferenceMutation", () => ({
  useUnitPreferenceMutation: () => ({ isPending: true, mutate: vi.fn() }),
}));

test("unit control reflects the saved preference and prevents overlapping saves", () => {
  const html = renderToStaticMarkup(
    <UnitPreferencesProvider units="mixed">
      <UnitPreferencesCard />
    </UnitPreferencesProvider>,
  );
  expect(html).toContain('value="mixed" selected');
  expect(html).toContain("disabled");
  expect(html).toContain("Saving units");
});
