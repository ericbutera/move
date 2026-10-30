import type { IconDefinition } from "@fortawesome/fontawesome-svg-core";
import {
  faBicycle,
  faCircleQuestion,
  faDumbbell,
  faPersonBiking,
  faPersonHiking,
  faPersonRunning,
  faPersonSwimming,
  faPersonWalking,
  faLungs,
} from "@fortawesome/free-solid-svg-icons";
import type { ActivityType } from "./types";

export const activityIcons: Record<ActivityType, IconDefinition | null> = {
  bike: faBicycle,
  road_bike: faBicycle,
  mountain_bike: null,
  gravel_bike: faBicycle,
  indoor_bike: faPersonBiking,
  virtual_bike: faPersonBiking,
  e_bike: faBicycle,
  e_mountain_bike: null,
  run: faPersonRunning,
  trail_run: faPersonRunning,
  virtual_run: faPersonRunning,
  walk: faPersonWalking,
  hike: faPersonHiking,
  swim: faPersonSwimming,
  workout: faDumbbell,
  cyclocross: faBicycle,
  breathwork: faLungs,
  multisport: faPersonRunning,
  unknown: faCircleQuestion,
};
