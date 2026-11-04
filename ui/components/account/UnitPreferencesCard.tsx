"use client";

import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import ApiErrorMessage from "../ui/ApiErrorMessage";
import { useUnitSystem } from "@/lib/unitPreferences";
import { useUnitPreferenceMutation } from "@/lib/useUnitPreferenceMutation";
import type { UnitSystem } from "@/lib/activityFormatting";

export default function UnitPreferencesCard() {
  const units = useUnitSystem();
  const save = useUnitPreferenceMutation();
  return (
    <AppCard>
      <CardHeader
        title="Display units"
        description="Choose units for distance, speed and elevation."
      />
      <label className="flex flex-col gap-2">
        Units
        <select
          className="select"
          value={units}
          disabled={save.isPending}
          onChange={(event) =>
            save.mutate({
              body: { unit_system: event.target.value as UnitSystem },
            })
          }
        >
          <option value="imperial">Imperial (mi, mph, ft)</option>
          <option value="metric">Metric (km, km/h, m)</option>
          <option value="mixed">Mixed (km, mph, m)</option>
        </select>
      </label>
      {save.error && <ApiErrorMessage error={save.error} />}
      {save.isPending && <p role="status">Saving units…</p>}
      {save.isSuccess && <p role="status">Units saved.</p>}
    </AppCard>
  );
}
