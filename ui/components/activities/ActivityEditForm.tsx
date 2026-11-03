import ActivityEditFields from "./ActivityEditFields";
import ActivityEditFooter from "./ActivityEditFooter";
import type { useActivityEditor } from "@/lib/useActivityEditor";

type Props = {
  editor: ReturnType<typeof useActivityEditor>;
  onClose: () => void;
};

export default function ActivityEditForm({ editor, onClose }: Props) {
  function submit(event: React.SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    editor.save();
  }
  return (
    <form className="mt-4 space-y-4" onSubmit={submit}>
      <ActivityEditFields
        draft={editor.draft}
        disabled={editor.pending}
        onChange={editor.change}
      />
      {editor.error && (
        <p role="alert" className="text-sm text-error">
          Unable to save activity. Your changes are still here; please try
          again.
        </p>
      )}
      <ActivityEditFooter
        pending={editor.pending}
        canSave={editor.canSave}
        onClose={onClose}
      />
    </form>
  );
}
