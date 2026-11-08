"use client";
import { useId } from "react";
import { recentRideYears } from "@/lib/rideYearFilter";
export default function YearFilterChoices({
  value,
  select,
}: {
  value: string;
  select: (year: string) => void;
}) {
  const name = useId();
  return (
    <fieldset className="space-y-2">
      <legend className="mb-2 font-semibold">Ride year</legend>
      {["", ...recentRideYears()].map((year) => (
        <label key={year} className="flex cursor-pointer items-center gap-2">
          <input
            type="radio"
            name={name}
            value={year}
            checked={year === value}
            onChange={() => select(year)}
            className="radio radio-sm"
          />
          {year || "All time"}
        </label>
      ))}
    </fieldset>
  );
}
