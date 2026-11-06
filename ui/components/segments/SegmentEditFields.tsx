import type { useSegmentEditor } from "@/lib/useSegmentEditor";

type Props = { editor: ReturnType<typeof useSegmentEditor> };

export default function SegmentEditFields({ editor }: Props) {
  return (
    <fieldset disabled={editor.pending} className="grid gap-4">
      <label className="fieldset">
        <span className="fieldset-legend">Name</span>
        <input
          className="input w-full"
          required
          maxLength={255}
          value={editor.title}
          onChange={(event) => editor.setTitle(event.target.value)}
        />
      </label>
    </fieldset>
  );
}
