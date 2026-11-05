"use client";
export default function HeatmapZoomPreset({ fit }: { fit?: () => void }) {
  return (
    <details className="dropdown dropdown-end">
      <summary className="btn btn-sm btn-ghost">Zoom preset</summary>
      <div className="dropdown-content z-30 mt-2 w-40 rounded-box border border-base-300 bg-base-100 p-2 shadow-xl">
        <button
          className="btn btn-sm btn-ghost w-full justify-start"
          type="button"
          disabled={!fit}
          onClick={(event) => {
            event.currentTarget.closest("details")?.removeAttribute("open");
            fit?.();
          }}
        >
          Full
        </button>
      </div>
    </details>
  );
}
