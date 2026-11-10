import type { ReportData } from "@/lib/reports";
import type { UnitSystem } from "@/lib/activityFormatting";
import GenericDataGrid from "../ui/GenericDataGrid";
import { reportYearColumns } from "./reportColumns";
export default function ReportSummary({
  data,
  units,
}: {
  data: ReportData;
  units: UnitSystem;
}) {
  return (
    <section aria-label="Yearly summary">
      <h2 className="mb-3 text-lg font-semibold">Yearly summary</h2>
      <GenericDataGrid
        label="Yearly summary"
        rows={data.years}
        columns={reportYearColumns(data.time_basis, units)}
        rowKey={(row) => String(row.year)}
        emptyMessage="No activities match these filters."
      />
    </section>
  );
}
