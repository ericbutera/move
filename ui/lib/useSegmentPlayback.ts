"use client";
import { useEffect, useRef, useState } from "react";
export function useSegmentPlayback(limit: number) {
  const [seconds, setSeconds] = useState(0),
    [playing, setPlaying] = useState(false),
    [speed, setSpeed] = useState(1);
  const position = useRef(0);
  function seek(next: number) {
    position.current = Math.max(0, Math.min(limit, next));
    setSeconds(position.current);
  }
  function toggle() {
    if (position.current >= limit) seek(0);
    setPlaying((value) => !value);
  }
  useEffect(() => {
    if (!playing) return;
    let frame = 0,
      last: number | null = null;
    function tick(now: number) {
      const delta = last == null ? 0 : (now - last) / 1000;
      last = now;
      position.current = Math.min(limit, position.current + delta * speed);
      setSeconds(position.current);
      if (position.current >= limit) setPlaying(false);
      else frame = requestAnimationFrame(tick);
    }
    frame = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frame);
  }, [playing, speed, limit]);
  return { seconds, playing, speed, seek, toggle, setSpeed };
}
