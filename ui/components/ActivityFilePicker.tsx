import fileExtensions from "@/lib/manualUploadFileTypes.json";

export default function ActivityFilePicker({
  disabled,
  onChange,
}: {
  disabled: boolean;
  onChange: (files: File[]) => void;
}) {
  return (
    <input
      type="file"
      className="file-input file-input-bordered w-full"
      accept={fileExtensions.join(",")}
      multiple
      required
      disabled={disabled}
      aria-label="Activity file"
      onChange={(event) => onChange(Array.from(event.target.files ?? []))}
    />
  );
}
