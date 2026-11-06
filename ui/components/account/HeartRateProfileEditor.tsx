"use client";

import { formatDateTime } from "@/lib/dateFormatting";
import HeartRateProfileForm from "./HeartRateProfileForm";
import {
  useSaveHeartRateProfile,
  type HeartRateProfile,
} from "@/lib/useHeartRateProfiles";

type Props = {
  profile?: HeartRateProfile;
  onSelect: (profile?: HeartRateProfile) => void;
};

export default function HeartRateProfileEditor({ profile, onSelect }: Props) {
  const save = useSaveHeartRateProfile(onSelect);
  return (
    <>
      {profile && (
        <p className="text-sm font-medium">
          Editing settings from {formatDateTime(profile.effective_date)}
        </p>
      )}
      <HeartRateProfileForm
        key={`${profile?.effective_date}:${profile?.ceilings_bpm.join(",")}`}
        profile={profile}
        saving={save.isPending}
        onSave={(body) => save.mutate({ body })}
      />
      <button
        type="button"
        className="btn btn-ghost"
        onClick={() => {
          onSelect(undefined);
          save.reset();
        }}
      >
        New effective date
      </button>
    </>
  );
}
