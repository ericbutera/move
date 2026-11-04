"use client";

import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import ApiErrorMessage from "../ui/ApiErrorMessage";
import Pagination from "../ui/Pagination";
import HeartRateProfileEditor from "./HeartRateProfileEditor";
import HeartRateProfileHistory from "./HeartRateProfileHistory";
import { useHeartRateProfiles } from "@/lib/useHeartRateProfiles";

export default function HeartRateProfilesCard() {
  const { query, page, setPage, selected, select } = useHeartRateProfiles();
  return (
    <AppCard>
      <CardHeader
        title="Heart-rate zones"
        description="Set four zone ceilings in bpm. Settings apply from the selected UTC date until the next dated setting."
      />
      <p className="text-sm">
        Completed activities keep the settings used. Rebuild an activity&apos;s
        analysis to apply changed settings to it.
      </p>
      <HeartRateProfileEditor profile={selected} onSelect={select} />
      {query.isPending && <p role="status">Loading dated settings…</p>}
      {query.error && <ApiErrorMessage error={query.error} />}
      {query.data && (
        <HeartRateProfileHistory
          profiles={query.data.items}
          onSelect={select}
        />
      )}
      <Pagination
        page={page}
        perPage={25}
        total={query.data?.total}
        disabled={query.isFetching}
        onPageChange={setPage}
      />
    </AppCard>
  );
}
