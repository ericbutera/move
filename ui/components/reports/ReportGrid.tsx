import type { ReportData, ReportDefinition } from "@/lib/reports";
import type { UnitSystem } from "@/lib/activityFormatting";
import GenericDataGrid from "../ui/GenericDataGrid";
import Pagination from "../ui/Pagination";
import { reportActivityColumns } from "./reportColumns";
type Props = {
  data: ReportData;
  definition: ReportDefinition;
  units: UnitSystem;
  onPageChange: (page: number) => void;
};
export default function ReportGrid({
  data,
  definition,
  units,
  onPageChange,
}: Props) {
  return (
    <section aria-label="Report activities">
      <h2 className="mb-3 text-lg font-semibold">Activities</h2>
      <GenericDataGrid
        label="Report activities"
        rows={data.entries}
        columns={reportActivityColumns(definition, units, data.time_basis)}
        rowKey={(entry) => entry.id}
        emptyMessage="No activities match these filters."
      />
      <Pagination
        page={data.page}
        perPage={data.per_page}
        total={data.total}
        onPageChange={onPageChange}
      />
    </section>
  );
}
