import { beforeEach, expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityMapRendererImage from "./ActivityMapRendererImage";
import SavedActivityMapImage from "./SavedActivityMapImage";
const mocks = vi.hoisted(() => ({
  theme: "light",
  failed: false,
  fail: vi.fn(),
}));
vi.mock("next-themes", () => ({
  useTheme: () => ({ resolvedTheme: mocks.theme }),
}));
vi.mock("react", async () => ({
  ...(await vi.importActual("react")),
  useState: () => [mocks.failed, mocks.fail],
}));
vi.mock("next/image", () => ({
  default: ({ src, alt }: { src: string; alt: string }) => (
    <span data-src={src}>{alt}</span>
  ),
}));
beforeEach(() => {
  mocks.theme = "light";
  mocks.failed = false;
  vi.clearAllMocks();
});
test("changing theme gives the preview a fresh image state", () => {
  const light = ActivityMapRendererImage({ id: "ride", title: "Ride" });
  mocks.theme = "dark";
  const dark = ActivityMapRendererImage({ id: "ride", title: "Ride" });
  expect(dark.key).not.toBe(light.key);
  expect(renderToStaticMarkup(dark)).toContain(
    "/api/activities/ride/map.png?theme=dark",
  );
});
test("failed previews retain card space and offer an explicit retry", () => {
  mocks.failed = true;
  const html = renderToStaticMarkup(
    <SavedActivityMapImage
      id="ride"
      title="Ride"
      theme="light"
      eager={false}
    />,
  );
  expect(html).toContain("aspect-[10/3]");
  expect(html).toContain("Retry preview");
  expect(html).toContain("Saved map preview unavailable.");
});
