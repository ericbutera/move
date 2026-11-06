import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { activityProcessingControls } from "@/tests/fixtures/activityProcessing";
import ActivityRebuildActions from "./ActivityRebuildActions";
test("running processing disables duplicate menu actions", () => {
  const html = renderToStaticMarkup(
    <ul>
      <ActivityRebuildActions processing={activityProcessingControls(true)} />
    </ul>,
  );
  expect(html.match(/disabled=""/g)).toHaveLength(2);
  expect(html).toContain("Reprocess original");
});
