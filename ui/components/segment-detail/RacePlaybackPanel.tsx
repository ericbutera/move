import type { useRaceViewer } from "@/lib/useRaceViewer";
import RaceRiders from "./RaceRiders";
import RaceMapFollowControl from "./RaceMapFollowControl";
import RacePlaybackControls from "./RacePlaybackControls";
export default function RacePlaybackPanel({
  viewer,
  remove,
}: {
  viewer: ReturnType<typeof useRaceViewer>;
  remove: (id: string) => void;
}) {
  return (
    <div className="pointer-events-auto absolute inset-x-0 bottom-0 p-4 pb-8 sm:p-6 sm:pb-8">
      <div className="mx-auto flex w-full max-w-7xl flex-col gap-3">
        <RaceRiders rows={viewer.rows} remove={remove} />
        <div className="relative h-8">
          <RaceMapFollowControl
            value={viewer.follow}
            change={viewer.setFollow}
          />
        </div>
        <RacePlaybackControls playback={viewer.playback} limit={viewer.limit} />
      </div>
    </div>
  );
}
