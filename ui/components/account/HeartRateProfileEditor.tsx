"use client";

import ApiErrorMessage from "../ui/ApiErrorMessage";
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
      <HeartRateProfileForm
        key={`${profile?.effective_date}:${profile?.ceilings_bpm.join(",")}`}
        profile={profile}
        saving={save.isPending}
        onSave={(body) => save.mutate({ body })}
      />
      {save.error && <ApiErrorMessage error={save.error} />}
      {save.isSuccess && (
        <p role="status">
          Settings saved. Existing activity results are unchanged.
        </p>
      )}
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
