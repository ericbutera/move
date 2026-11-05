import Link from "next/link";
import type { MapBasemap } from "@/lib/mapBasemap";
import MapBasemapControls from "../ui/MapBasemapControls";
type Props = {
  href: string;
  title: string;
  basemap: MapBasemap;
  change: (value: MapBasemap) => void;
};
export default function RaceHeader({ href, title, basemap, change }: Props) {
  return (
    <header className="pointer-events-auto flex flex-wrap items-start justify-between gap-3 p-4 pr-14 sm:p-6 sm:pr-16">
      <div className="flex min-w-0 items-center gap-3 overflow-x-auto pb-1">
        <Link
          href={href}
          className="btn btn-sm border border-base-300 bg-base-100 text-base-content shadow-sm"
        >
          ← Back
        </Link>
        <MapBasemapControls value={basemap} change={change} />
      </div>
      <div className="card w-full max-w-xs bg-base-100 text-base-content shadow-xl sm:w-auto sm:max-w-sm">
        <div className="card-body gap-1 px-4 py-3 text-right sm:px-5">
          <p className="text-[0.68rem] font-semibold uppercase tracking-[0.18em] text-base-content/55">
            Race viewer
          </p>
          <h1 className="text-lg font-semibold leading-tight">{title}</h1>
        </div>
      </div>
    </header>
  );
}
