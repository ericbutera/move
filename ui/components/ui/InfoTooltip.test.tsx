import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import InfoTooltip from "./InfoTooltip";
test.each([
  ["info", "circle-info"],
  ["help", "circle-question"],
] as const)(
  "%s tooltip keeps its accessible explanation and shared icon",
  (icon, name) => {
    const html = renderToStaticMarkup(
      <InfoTooltip
        label="Metric details"
        tip="Saved measurement explanation"
        icon={icon}
      />,
    );
    expect(html).toContain(`data-icon="${name}"`);
    expect(html).toContain('aria-label="Metric details"');
    expect(html).toContain('data-tip="Saved measurement explanation"');
  },
);
