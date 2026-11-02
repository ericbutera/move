"use client";

import type { components } from "@/lib/openapi";

type Provider = components["schemas"]["ArchiveStatus"]["provider"];
type Props = {
  disabled: boolean;
  onFile: (file: File | null) => void;
  onProvider: (provider: Provider) => void;
};

export default function ArchivePicker({ disabled, onFile, onProvider }: Props) {
  return (
    <>
      <label className="flex flex-col gap-2">
        Export provider
        <select
          className="select"
          disabled={disabled}
          defaultValue="garmin"
          onChange={(event) => onProvider(event.target.value as Provider)}
        >
          <option value="garmin">Garmin</option>
          <option value="strava">Strava</option>
        </select>
      </label>
      <label className="flex flex-col gap-2">
        History ZIP file (up to 8 GB)
        <input
          className="file-input w-full"
          type="file"
          accept=".zip"
          disabled={disabled}
          onChange={(event) => onFile(event.target.files?.[0] ?? null)}
        />
      </label>
    </>
  );
}
