export default function HeartRateProfileActions({
  saving,
}: {
  saving: boolean;
}) {
  return (
    <>
      <div className="flex flex-wrap gap-2">
        <button className="btn btn-primary" type="submit" value="save">
          Save ceilings
        </button>
        <button
          className="btn btn-outline"
          type="submit"
          value="disable"
          formNoValidate
        >
          Disable zones from this date
        </button>
      </div>
      {saving && <p role="status">Saving heart-rate settings…</p>}
    </>
  );
}
