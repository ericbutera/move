import type { Provider } from "@/lib/bulk/api";

type Props = {
  provider: Provider;
  setProvider: (provider: Provider) => void;
  setFile: (file: File | null) => void;
  disabled: boolean;
};
export default function Selection({
  provider,
  setProvider,
  setFile,
  disabled,
}: Props) {
  return (
    <fieldset disabled={disabled} className="space-y-4">
      <label className="flex flex-col gap-2">
        Export provider
        <select
          aria-label="Export provider"
          className="select"
          value={provider}
          onChange={(event) => setProvider(event.target.value as Provider)}
        >
          <option value="garmin">Garmin Connect export</option>
          <option value="strava">Strava account export</option>
        </select>
      </label>
      <label className="flex flex-col gap-2">
        Export archive (up to 2 GiB)
        <input
          className="file-input"
          type="file"
          onChange={(event) => setFile(event.target.files?.[0] ?? null)}
        />
      </label>
    </fieldset>
  );
}
