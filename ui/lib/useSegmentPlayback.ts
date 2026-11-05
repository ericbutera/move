"use client";
import { useState } from "react";
import { usePlaybackClock } from "./usePlaybackClock";
export function useSegmentPlayback(limit: number, initialSpeed = 1) {
  const [speed, setSpeed] = useState(initialSpeed);
  return { ...usePlaybackClock(limit, speed), speed, setSpeed };
}
