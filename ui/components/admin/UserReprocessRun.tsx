"use client";

import { useUserReprocess } from "@/lib/useUserReprocess";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import UserReprocessActions from "./UserReprocessActions";
import UserReprocessStatus from "./UserReprocessStatus";

export default function UserReprocessRun({ userID }: { userID: string }) {
  const controller = useUserReprocess(userID);
  return (
    <AppCard>
      <CardHeader title="Account activity reprocessing" />
      <p className="break-all font-mono text-sm">{userID}</p>
      <p>
        Reprocess retained originals for every current activity, then refresh
        analysis, fitness and achievements. Originals and manual edits are
        retained. Deleted activities are excluded.
      </p>
      <p className="text-sm text-base-content/70">
        Activities added after this request are handled by their normal import.
        Refresh to read progress.
      </p>
      <UserReprocessActions controller={controller} />
      {controller.query.data && (
        <UserReprocessStatus status={controller.query.data} />
      )}
    </AppCard>
  );
}
