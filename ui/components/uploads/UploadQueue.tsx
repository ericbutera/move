import type { useUploadStatus } from "@/lib/uploads/useUploadStatus";
import UploadQueueRow from "./UploadQueueRow";
import UploadQueueHeader from "./UploadQueueHeader";

type Props = {
  file: File | null;
  processing: ReturnType<typeof useUploadStatus>;
  onRetry: () => void;
  onAllow: () => void;
};

export default function UploadQueue({ file, ...props }: Props) {
  return (
    <section
      className="mt-6 rounded-box border border-base-300 bg-base-100 p-4"
      aria-label="Upload queue"
    >
      <UploadQueueHeader fetching={props.processing.status.isFetching} />
      {file ? (
        <div className="mt-4 overflow-x-auto">
          <table className="table table-zebra table-sm">
            <thead className="sticky top-0 z-10 bg-base-100">
              <tr>
                <th>Status</th>
                <th>File</th>
                <th>Result</th>
              </tr>
            </thead>
            <tbody>
              <UploadQueueRow file={file} {...props} />
            </tbody>
          </table>
        </div>
      ) : (
        <div className="alert mt-4">
          <span>
            No uploads yet. Upload an original FIT, TCX, or GPX recording.
          </span>
        </div>
      )}
    </section>
  );
}
