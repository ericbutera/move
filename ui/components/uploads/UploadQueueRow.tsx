import type { useUploadStatus } from "@/lib/uploads/useUploadStatus";
import { getExtension } from "@/lib/uploads/fileFormatting";
import ImportProgress from "./ImportProgress";
import ImportStatusBadge from "./ImportStatusBadge";

type Props = {
  file: File;
  processing: ReturnType<typeof useUploadStatus>;
  onRetry: () => void;
  onAllow: () => void;
};

export default function UploadQueueRow({ file, ...props }: Props) {
  return (
    <tr className="h-12" title={file.name}>
      <td>
        <ImportStatusBadge status={props.processing.status.data?.status} />
      </td>
      <td className="min-w-[12rem] max-w-xs">
        <span className="truncate font-medium text-base-content">
          {file.name}
        </span>
        <div className="text-xs uppercase text-base-content/50">
          {getExtension(file.name)}
        </div>
      </td>
      <td className="text-base-content/65">
        <ImportProgress {...props} />
      </td>
    </tr>
  );
}
