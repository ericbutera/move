import ActivityFilePicker from "../ActivityFilePicker";
import SelectedFiles from "./SelectedFiles";

export default function ManualUploadForm({
  files,
  loading,
  onFiles,
  onUpload,
}: {
  files: File[];
  loading: boolean;
  onFiles: (files: File[]) => void;
  onUpload: () => void;
}) {
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        onUpload();
      }}
    >
      <fieldset
        className="fieldset rounded-box border border-base-300 bg-base-200 p-4"
        disabled={loading}
      >
        <legend className="fieldset-legend">Activity file</legend>
        <ActivityFilePicker disabled={loading} onChange={onFiles} />
        <SelectedFiles files={files} />
        <div className="mt-4 flex flex-wrap items-center gap-3">
          <button
            type="submit"
            className="btn btn-primary"
            disabled={files.length === 0 || loading}
          >
            {loading && <span className="loading loading-spinner loading-xs" />}
            {loading ? "Queueing activities…" : "Upload activities"}
          </button>
          <span className="badge badge-ghost">Maximum file size: 50 MB</span>
        </div>
      </fieldset>
    </form>
  );
}
