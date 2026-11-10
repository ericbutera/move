import type { ReportDefinition, ReportQuery } from "@/lib/reports";
import CardHeader from "../ui/CardHeader";
import InfoTooltip from "../ui/InfoTooltip";
import ReportExport from "./ReportExport";
type Props = {
  definition: ReportDefinition;
  filters: ReportQuery;
  disabled: boolean;
};
export default function ReportHeader({ definition, filters, disabled }: Props) {
  const help = `${definition.description} Export CSV downloads the complete applied selection, with distances and ascent in meters and time in seconds.`;
  return (
    <CardHeader
      title={definition.title}
      titleExtras={
        <InfoTooltip
          label={`About ${definition.title}`}
          tip={help}
          icon="help"
        />
      }
      actions={<ReportExport filters={filters} disabled={disabled} />}
    />
  );
}
