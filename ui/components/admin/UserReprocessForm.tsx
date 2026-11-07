import type { FormEvent } from "react";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";

export default function UserReprocessForm({
  onSelect,
}: {
  onSelect: (id: string) => void;
}) {
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    onSelect(
      String(new FormData(event.currentTarget).get("user_id") ?? "").trim(),
    );
  }
  return (
    <AppCard>
      <CardHeader title="Reprocess an account's activities" />
      <p>
        Choose a Move user ID to inspect its latest reprocessing run and start a
        full refresh.
      </p>
      <form onSubmit={submit} className="flex flex-col gap-3">
        <label className="flex flex-col gap-1">
          User ID
          <input
            name="user_id"
            className="input w-full font-mono"
            required
            pattern="[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}"
          />
        </label>
        <button className="btn btn-primary self-start" type="submit">
          Load account
        </button>
      </form>
    </AppCard>
  );
}
