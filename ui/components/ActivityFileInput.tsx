"use client";

export default function ActivityFileInput({
  disabled,
  onChange,
}: {
  disabled: boolean;
  onChange: (file: File | null) => void;
}) {
  return (
    <label className="form-control">
      <span>Activity file</span>
      <input
        type="file"
        className="file-input file-input-bordered w-full"
        accept=".fit,.gpx,.tcx"
        required
        disabled={disabled}
        onChange={(event) => onChange(event.target.files?.[0] ?? null)}
      />
    </label>
  );
}
