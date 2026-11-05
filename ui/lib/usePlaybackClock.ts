"use client";
import { useEffect, useRef, useState } from "react";
export function usePlaybackClock(limit: number, rate: number) {
  const [seconds, setSeconds] = useState(0),
    [playing, setPlaying] = useState(false);
  const position = useRef(0);
  function seek(next: number) {
    position.current = Math.max(0, Math.min(limit, next));
    setSeconds(position.current);
    setPlaying(false);
  }
  function toggle() {
    if (position.current >= limit) seek(0);
    setPlaying((value) => !value && limit > 0);
  }
  useEffect(() => {
    if (!playing) return;
    let frame = 0,
      last: number | null = null;
    function tick(now: number) {
      const delta = last == null ? 0 : (now - last) / 1000;
      last = now;
      position.current = Math.min(limit, position.current + delta * rate);
      setSeconds(position.current);
      if (position.current >= limit) setPlaying(false);
      else frame = requestAnimationFrame(tick);
    }
    frame = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frame);
  }, [playing, rate, limit]);
  return {
    seconds: Math.min(seconds, limit),
    playing: playing && seconds < limit,
    seek,
    toggle,
  };
}
export type PlaybackClock = ReturnType<typeof usePlaybackClock>;
