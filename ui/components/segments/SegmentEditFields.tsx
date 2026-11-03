import type { useSegmentEditor } from "@/lib/useSegmentEditor";
import type { Segment } from "@/lib/segments";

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
      <label className="fieldset">
        <span className="fieldset-legend">Type</span>
        <select
          className="select w-full"
          value={editor.mode}
          onChange={(event) =>
            editor.setMode(event.target.value as Segment["mode"])
          }
        >
          <option value="xc">XC</option>
          <option value="dh">DH</option>
        </select>
      </label>
    </fieldset>
  );
}
