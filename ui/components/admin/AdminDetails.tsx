import Modal from "../ui/Modal";

type Props = {
  title: string;
  fields: Array<[string, string | number]>;
  onClose: () => void;
};

export default function AdminDetails(props: Props) {
  return (
    <Modal title={props.title} disabled={false} onClose={props.onClose}>
      <dl className="mt-4 space-y-3 text-sm">
        {props.fields.map(([label, value]) => (
          <div key={label}>
            <dt className="font-semibold">{label}</dt>
            <dd className="break-all">{value}</dd>
          </div>
        ))}
      </dl>
      <div className="modal-action">
        <button type="button" className="btn" onClick={props.onClose}>
          Close
        </button>
      </div>
    </Modal>
  );
}
