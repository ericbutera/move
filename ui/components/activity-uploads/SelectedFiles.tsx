import { formatBytes } from "@/lib/uploadPresentation";

export default function SelectedFiles({ files }: { files: File[] }) {
  return (
    <div className="card bg-base-100 shadow-sm">
      <div className="card-body p-4 text-sm text-base-content/70">
        {files.length === 0 ? (
          <span>Choose one or more .fit, .tcx or .gpx files.</span>
        ) : (
          <ul className="space-y-2">
            {files.map((file, index) => (
              <li
                key={`${file.name}-${index}`}
                className="flex flex-wrap items-center justify-between gap-3"
              >
                <span className="min-w-0 break-all font-medium text-base-content">
                  {file.name}
                </span>
                <span>{formatBytes(file.size)}</span>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  );
}
