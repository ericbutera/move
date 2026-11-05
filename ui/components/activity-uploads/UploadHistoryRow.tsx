import Link from "next/link";
import {
  formatBytes,
  uploadBadge,
  type UploadReceipt,
} from "@/lib/uploadPresentation";
import { formatDateTime } from "@/lib/dateFormatting";

export default function UploadHistoryRow({
  upload,
}: {
  upload: UploadReceipt;
}) {
  return (
    <tr className="h-12" title={upload.filename}>
      <td>
        <span className={uploadBadge(upload.status)}>{upload.status}</span>
      </td>
      <td className="min-w-[12rem] max-w-xs">
        <div className="truncate font-medium text-base-content">
          {upload.filename}
        </div>
        <div className="text-xs text-base-content/50">
          {formatBytes(upload.size_bytes)}
        </div>
      </td>
      <td className="whitespace-nowrap text-base-content/65">
        {formatDateTime(upload.created_at, null)}
      </td>
      <td className="text-base-content/65">
        {upload.activity_id ? (
          <Link
            href={`/activities/${upload.activity_id}`}
            className="link link-hover"
          >
            Open activity
          </Link>
        ) : (
          (upload.message ?? "Waiting for processing")
        )}
      </td>
    </tr>
  );
}
