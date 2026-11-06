import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { activityProcessingControls } from "@/tests/fixtures/activityProcessing";
import ActivityActionMenu from "./ActivityActionMenu";
import ActivityEditFields from "./ActivityEditFields";
import EditFooter from "../ui/EditFooter";
import { activityDraft } from "@/lib/activityEdit";
import { activityDetailsFixture } from "@/tests/fixtures/activity";

test("Bike editing controls expose the metadata fields and keep save disabled without changes", () => {
  const html = renderToStaticMarkup(
    <>
      <ActivityActionMenu
        id="ride"
        processing={activityProcessingControls()}
        deleting={false}
        onEdit={() => undefined}
        onDelete={() => undefined}
      />
      <ActivityEditFields
        draft={activityDraft(activityDetailsFixture)}
        disabled={false}
        onChange={() => undefined}
      />
      <EditFooter pending={false} canSave={false} onClose={() => undefined} />
    </>,
  );
  for (const text of [
    "Open activity actions",
    "Edit activity",
    "Delete activity",
    "Title",
    "Activity type",
    "Training / race",
    "Location",
    "Description",
    "Private notes",
    "Gear name",
    "Save",
    "Cancel",
  ])
    expect(html).toContain(text);
  expect(html).toContain('type="submit" class="btn btn-primary" disabled');
});
