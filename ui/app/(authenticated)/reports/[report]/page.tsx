import { notFound } from "next/navigation";
import { findReport } from "@/lib/reports";
import ReportPage from "@/components/reports/ReportPage";
import PageContent from "@/components/ui/PageContent";
export default async function Report({
  params,
}: {
  params: Promise<{ report: string }>;
}) {
  const { report } = await params;
  const definition = findReport(report);
  if (!definition) notFound();
  return (
    <PageContent>
      <ReportPage key={definition.id} definition={definition} />
    </PageContent>
  );
}
