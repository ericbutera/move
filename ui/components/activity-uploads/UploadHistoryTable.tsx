import UploadHistoryRow from "./UploadHistoryRow";
import type { UploadReceipt } from "@/lib/uploadPresentation";

export default function UploadHistoryTable({
  uploads,
}: {
  uploads: UploadReceipt[];
}) {
  return (
    <div className="mt-4 max-h-[28rem] w-full min-w-0 max-w-full overflow-auto">
      <table className="table table-zebra table-sm">
        <caption className="sr-only">Uploaded activity files</caption>
        <thead className="sticky top-0 z-10 bg-base-100">
          <tr>
            <th>Status</th>
            <th>File</th>
            <th>Queued</th>
            <th>Result</th>
          </tr>
        </thead>
        <tbody>
          {uploads.map((upload) => (
            <UploadHistoryRow key={upload.id} upload={upload} />
          ))}
        </tbody>
      </table>
    </div>
  );
}
