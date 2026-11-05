"use client";
import { useEffect, useState } from "react";
import RouteMapNavigationControl, {
  type RouteMapOverlayLayers,
} from "./RouteMapNavigationControl";

export function useMapNavigation(layers?: RouteMapOverlayLayers) {
  const [navigation] = useState(() => new RouteMapNavigationControl());
  useEffect(() => navigation.setLayers(layers), [navigation, layers]);
  return navigation;
}
