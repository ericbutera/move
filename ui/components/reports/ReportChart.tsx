import { useState } from "react";
import ReportPlot, { type ReportChartProps } from "./ReportPlot";
import ReportSelect from "./ReportSelect";
import ReportLegend from "./ReportLegend";
const graphStyle = {
  key: "graph",
  label: "Graph",
  options: [
    { value: "bar", label: "Bars" },
    { value: "line", label: "Lines" },
  ],
};
export default function ReportChart(props: ReportChartProps) {
  const heartRate =
    props.definition.metric === "average_hr" ||
    props.definition.metric === "max_hr";
  const [style, setStyle] = useState(heartRate ? "line" : "bar");
  return (
    <section aria-label={`${props.definition.title} graph`}>
      <div className="mb-3 w-40 max-w-full">
        <ReportSelect field={graphStyle} value={style} onChange={setStyle} />
      </div>
      <ReportPlot {...props} style={style} />
      <ReportLegend sports={props.data.sports} />
    </section>
  );
}
