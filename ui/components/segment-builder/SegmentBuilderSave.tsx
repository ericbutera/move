import type { useSegmentBuilderDraft } from "@/lib/useSegmentBuilderDraft";
import ApiErrorMessage from "../ui/ApiErrorMessage";
export default function SegmentBuilderSave({
  draft,
}: {
  draft: ReturnType<typeof useSegmentBuilderDraft>;
}) {
  return (
    <form
      className="space-y-3"
      onSubmit={(event) => {
        event.preventDefault();
        void draft.save();
      }}
    >
      <label className="form-control block">
        <span className="label-text">Segment name</span>
        <input
          className="input input-bordered mt-2 w-full bg-base-100"
          required
          maxLength={255}
          value={draft.title}
          onChange={(event) => draft.setTitle(event.target.value)}
        />
      </label>
      <button
        className="btn btn-primary"
        type="submit"
        disabled={draft.mutation.isPending || !draft.title.trim()}
      >
        {draft.mutation.isPending ? "Saving…" : "Save segment"}
      </button>
      {draft.mutation.isError && (
        <div role="alert" className="text-error">
          <ApiErrorMessage error={draft.mutation.error} />
        </div>
      )}
    </form>
  );
}
