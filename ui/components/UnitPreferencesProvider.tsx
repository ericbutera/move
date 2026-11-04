"use client";

import type { ReactNode } from "react";
import { UnitPreferencesContext } from "@/lib/unitPreferences";
import type { UnitSystem } from "@/lib/activityFormatting";

type Props = { units: UnitSystem; children: ReactNode };

export default function UnitPreferencesProvider({ units, children }: Props) {
  return (
    <UnitPreferencesContext value={units}>{children}</UnitPreferencesContext>
  );
}
