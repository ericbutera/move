import { FITNESS_FORM_ZONES, formZoneRange } from "@/lib/fitnessPresentation";
import type { FitnessDay } from "@/lib/fitness";
import FitnessChart from "./FitnessChart";
export default function FitnessForm({ points }: { points: FitnessDay[] }) {
  return (
    <div className="rounded-box border border-base-300 bg-base-200 p-4">
      <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-lg font-semibold text-base-content">Form</h2>
          <p className="text-sm text-base-content/70">
            Negative form means you are carrying fatigue. Positive form means
            you are getting fresher.
          </p>
        </div>
        <div
          className="flex flex-wrap gap-2 text-xs text-base-content/75"
          aria-label="Form zones"
        >
          {FITNESS_FORM_ZONES.map((zone, index) => (
            <span
              key={zone.label}
              className={"badge badge-outline " + zone.badge}
            >
              {zone.label} {formZoneRange(index)}
            </span>
          ))}
        </div>
      </div>
      <FitnessChart points={points} fitness={false} fatigue={false} form />
    </div>
  );
}
