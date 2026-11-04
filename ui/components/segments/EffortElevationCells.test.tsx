import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import UnitPreferencesProvider from "@/components/UnitPreferencesProvider";
import EffortElevationCells from "./EffortElevationCells";

function cells(ascent: number | null, grade: number | null) {
  return renderToStaticMarkup(
    <UnitPreferencesProvider units="metric">
      <table>
        <tbody>
          <tr>
            <EffortElevationCells ascent={ascent} grade={grade} />
          </tr>
        </tbody>
      </table>
    </UnitPreferencesProvider>,
  );
}

test("effort elevation distinguishes accumulated ascent from negative net grade", () => {
  const html = cells(20, -7.5);
  expect(html).toContain("20 m");
  expect(html).toContain("-7.5%");
  expect(html).toContain("recorded heights");
});

test("complete flat coverage remains zero while incomplete coverage is unavailable", () => {
  expect(cells(0, 0)).toContain("0 m");
  expect(cells(0, 0)).toContain("0.0%");
  expect(cells(null, null)).toContain("--");
  expect(cells(null, null)).not.toContain("0 m");
});
