import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { effortAttempt } from "@/tests/fixtures/effort";
import { liveRows } from "@/lib/segmentDetail";
import RaceRiderCard from "./RaceRiderCard";
import ComparisonAthleteRow from "./ComparisonAthleteRow";
import PlaybackControls from "./PlaybackControls";
import RaceMapFollowControl from "./RaceMapFollowControl";
const row = liveRows([effortAttempt("Morning ride")], 2.5)[0];
const remove = () => undefined;
test("race card retains selection number, leader gap, sensor details and removal", () => {
  const html = renderToStaticMarkup(
    <RaceRiderCard row={row} rider="Eric" remove={remove} />,
  );
  for (const label of [
    "Eric",
    "Morning ride",
    "Lead",
    "40 rpm",
    "Remove Morning ride",
    "group-focus-within:block",
  ])
    expect(html).toContain(label);
});
test("comparison table and race card expose the same live sensors", () => {
  const html = renderToStaticMarkup(
    <table>
      <tbody>
        <ComparisonAthleteRow row={row} rider="Eric" remove={remove} />
      </tbody>
    </table>,
  );
  expect(html).toContain("40 rpm");
  expect(html).toContain("120");
});
test("empty playback disables both play and timeline", () => {
  const playback = { seconds: 0, playing: false, seek: remove, toggle: remove };
  const html = renderToStaticMarkup(
    <PlaybackControls playback={playback} limit={0}>
      Auto
    </PlaybackControls>,
  );
  expect(html.match(/disabled=""/g)).toHaveLength(2);
  expect(html).toContain('max="1"');
});
test("playback keeps elapsed time above the full-width mobile timeline", () => {
  const playback = { seconds: 5, playing: false, seek: remove, toggle: remove };
  const html = renderToStaticMarkup(
    <PlaybackControls playback={playback} limit={25}>
      Speed
    </PlaybackControls>,
  );
  expect(html).toContain("5s / 25s");
  expect(html).toContain("btn-primary");
  expect(html.indexOf("5s / 25s")).toBeLessThan(
    html.indexOf('aria-label="Playback timeline"'),
  );
});

test("race follow control reflects the saved viewer selection", () => {
  const html = renderToStaticMarkup(
    <RaceMapFollowControl value={true} change={remove} />,
  );
  expect(html).toContain("Follow leader");
  expect(html).toContain('checked=""');
});
