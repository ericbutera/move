"use client";

import { createContext, useContext } from "react";
import { DEFAULT_UNIT_SYSTEM, type UnitSystem } from "./activityFormatting";

export const UnitPreferencesContext =
  createContext<UnitSystem>(DEFAULT_UNIT_SYSTEM);

export function useUnitSystem() {
  return useContext(UnitPreferencesContext);
}
