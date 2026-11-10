import { fetchWithRequestContext } from "./api";
import type { ReportQuery } from "./reports";
export function reportExportURL(apiURL: string, query: ReportQuery) {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(query)) {
    if (key === "page" || key === "per_page" || value == null) continue;
    if (Array.isArray(value)) value.forEach((item) => params.append(key, item));
    else params.set(key, String(value));
  }
  return `${apiURL}/reports/export?${params}`;
}
export async function downloadReport(apiURL: string, query: ReportQuery) {
  const response = await fetchWithRequestContext(
    reportExportURL(apiURL, query),
  );
  const url = URL.createObjectURL(await response.blob());
  const link = document.createElement("a");
  link.href = url;
  link.download = `move-${query.report}.csv`;
  document.body.append(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}
