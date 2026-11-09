import { expect, test } from "vitest";
import { Line, LineChart, Scatter, ScatterChart, XAxis, YAxis } from "recharts";
import { progressPointFixture } from "@/tests/fixtures/progress";
import SegmentProgressChart from "./SegmentProgressChart";
import ProgressPerformanceBackground from "./ProgressPerformanceBackground";
test.each(["all", "year", "six_months", "month", "week", "day"])(
  "%s fills the plot between the first and last saved point without empty calendar padding",
  (range) => {
    const chart = SegmentProgressChart({
      points: [progressPointFixture],
      range,
    });
    const plot = chart.props.children.props.children;
    const axes = plot.props.children.flat();
    const dateAxis = axes.find(
      (child: { type: unknown }) => child.type === XAxis,
    );
    const timeAxis = axes.find(
      (child: { type: unknown }) => child.type === YAxis,
    );
    expect(dateAxis.props.domain).toEqual(["dataMin", "dataMax"]);
    expect(timeAxis.props.dataKey).toBe("duration_seconds");
    expect(chart.props.className).toContain("w-full min-w-0");
  },
);
test.each(["month", "week", "day"])(
  "%s uses independent scatter points and retains repeated efforts",
  (range) => {
    const points = [
      progressPointFixture,
      { ...progressPointFixture, effort_id: "second", duration_seconds: 45 },
    ];
    const chart = SegmentProgressChart({ points, range });
    const plot = chart.props.children.props.children;
    const series = plot.props.children.at(-1);
    expect(plot.type).toBe(ScatterChart);
    expect(series.type).toBe(Scatter);
    expect(series.props.line).toBe(false);
    expect(
      series.props.data.map((point: { effort_id: string }) => point.effort_id),
    ).toEqual(["second", "effort"]);
    expect(series.props.data[0].position).toBe(
      Date.parse(progressPointFixture.started_at),
    );
  },
);
test.each(["all", "year", "six_months"])(
  "%s keeps its best-per-period trend line",
  (range) => {
    const chart = SegmentProgressChart({
      points: [progressPointFixture],
      range,
    });
    const plot = chart.props.children.props.children;
    expect(plot.type).toBe(LineChart);
    expect(plot.props.children.at(-1).type).toBe(Line);
  },
);
test.each(["all", "year", "six_months", "month", "week", "day"])(
  "%s includes a background layer with saved performance values",
  (range) => {
    const chart = SegmentProgressChart({
      points: [progressPointFixture],
      range,
    });
    const plot = chart.props.children.props.children;
    const layer = plot.props.children.find(
      (child: { type: unknown }) =>
        child.type === ProgressPerformanceBackground,
    );
    expect(layer).toBeDefined();
    const summary = ["all", "year", "six_months"].includes(range);
    expect(layer.props.data[0].background_seconds).toBe(summary ? 30 : 25);
    expect(layer.props.data[0].background_percentile).toBe(summary ? 50 : 90);
  },
);
