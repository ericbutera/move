import { useId, type ChangeEvent } from "react";

type Props = {
  label: string;
  value: string;
  disabled: boolean;
  multiline?: boolean;
  onChange: (value: string) => void;
};

export default function ActivityTextField(props: Props) {
  const id = useId();
  const control = {
    id,
    value: props.value,
    disabled: props.disabled,
    onChange: (event: ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) =>
      props.onChange(event.target.value),
  };
  return (
    <div className="fieldset w-full">
      <label htmlFor={id} className="label">
        {props.label}
      </label>
      {props.multiline ? (
        <textarea {...control} className="textarea w-full" rows={3} />
      ) : (
        <input {...control} type="text" className="input w-full" />
      )}
    </div>
  );
}
