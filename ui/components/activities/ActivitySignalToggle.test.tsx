import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { signalSeries } from "@/lib/activitySignals";
import { signalPoint } from "@/tests/fixtures/activityAnalysis";
import ActivitySignalToggle from "./ActivitySignalToggle";
const series = signalSeries([
  signalPoint,
  { ...signalPoint, heart_rate_bpm: 150 },
])[0];
test.each([false, true])(
  "signal controls keep distinct unwrapped label and summary lines when selected=%s",
  (selected) => {
    const onToggle = vi.fn();
    const button = ActivitySignalToggle({
      series,
      selected,
      summaryId: "signals",
      onToggle,
    });
    const html = renderToStaticMarkup(button);
    expect(html).toContain("grid-cols-[auto_minmax(0,1fr)_auto]");
    expect(html).toContain('class="whitespace-nowrap font-medium"');
    expect(html).toContain("col-start-2 row-start-2 whitespace-nowrap");
    expect(html).toContain("Heart rate");
    expect(html).toContain("Shown peak 150 bpm");
    expect(html).toContain('aria-describedby="signals-heartRate"');
    expect(html).toContain(`aria-pressed="${selected}"`);
    button.props.onClick();
    expect(onToggle).toHaveBeenCalledOnce();
  },
);
