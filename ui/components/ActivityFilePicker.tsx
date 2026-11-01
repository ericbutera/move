"use client";

import fileExtensions from "@/lib/manualUploadFileTypes.json";

export default function ActivityFilePicker({
  disabled,
  onChange,
}: {
  disabled: boolean;
  onChange: (file: File | null) => void;
}) {
  return (
    <label className="form-control">
      <span>Activity file ({fileExtensions.join(", ")})</span>
      <input
        type="file"
        className="file-input file-input-bordered w-full"
        accept={fileExtensions.join(",")}
        required
        disabled={disabled}
        onChange={(event) => onChange(event.target.files?.[0] ?? null)}
      />
    </label>
  );
}
