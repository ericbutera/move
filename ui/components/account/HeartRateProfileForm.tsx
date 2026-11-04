"use client";

import type { FormEvent } from "react";
import HeartRateProfileActions from "./HeartRateProfileActions";
import HeartRateCeilingFields from "./HeartRateCeilingFields";
import {
  heartRateProfileBody,
  type HeartRateProfile,
} from "@/lib/useHeartRateProfiles";

type Props = {
  profile?: HeartRateProfile;
  saving: boolean;
  onSave: (value: HeartRateProfile) => void;
};

export default function HeartRateProfileForm({
  profile,
  saving,
  onSave,
}: Props) {
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const button = (event.nativeEvent as SubmitEvent)
      .submitter as HTMLButtonElement | null;
    onSave(
      heartRateProfileBody(
        new FormData(event.currentTarget),
        button?.value === "disable",
      ),
    );
  }
  return (
    <form onSubmit={submit}>
      <fieldset disabled={saving} className="flex flex-col gap-3">
        <label className="flex flex-col gap-1">
          Effective UTC date
          <input
            type="date"
            name="effective_date"
            className="input"
            required
            defaultValue={
              profile?.effective_date ?? new Date().toISOString().slice(0, 10)
            }
          />
        </label>
        <HeartRateCeilingFields ceilings={profile?.ceilings_bpm ?? []} />
        <HeartRateProfileActions saving={saving} />
      </fieldset>
    </form>
  );
}
