import { formatBytes, getExtension } from "@/lib/uploads/fileFormatting";

export default function SelectedRecording({ file }: { file: File | null }) {
  return (
    <div className="card bg-base-100 shadow-sm">
      <div className="card-body p-4 text-sm text-base-content/70">
        {file ? (
          <div className="space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="font-medium text-base-content">{file.name}</div>
              <span className="badge badge-neutral badge-outline uppercase">
                {getExtension(file.name)}
              </span>
            </div>
            <div>{formatBytes(file.size)}</div>
          </div>
        ) : (
          <span>Choose a .fit, .tcx, or .gpx file to seed the system.</span>
        )}
      </div>
    </div>
  );
}
