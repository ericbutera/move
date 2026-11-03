type Props = { pending: boolean; canSave: boolean; onClose: () => void };

export default function ActivityEditFooter(props: Props) {
  return (
    <div className="modal-action">
      <button
        type="button"
        className="btn btn-ghost"
        disabled={props.pending}
        onClick={props.onClose}
      >
        Cancel
      </button>
      <button
        type="submit"
        className="btn btn-primary"
        disabled={!props.canSave || props.pending}
      >
        {props.pending ? "Saving..." : "Save"}
      </button>
    </div>
  );
}
