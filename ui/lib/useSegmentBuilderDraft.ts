"use client";
import { useMemo, useState } from "react";
import { useCreateActivitySegment } from "./useCreateActivitySegment";
import {
  builderSelection,
  builderCrop,
  moveBuilderBoundary,
  selectedBuilderPoints,
  type BuilderSource,
} from "./segmentBuilder";
export function useSegmentBuilderDraft(source: BuilderSource) {
  const [title, setTitle] = useState(source.title.slice(0, 240) + " segment");
  const [selection, setSelection] = useState(() =>
    builderSelection(source.points),
  );
  const create = useCreateActivitySegment(source.activity_id);
  const points = useMemo(
    () => selectedBuilderPoints(source.points, selection),
    [source.points, selection],
  );
  function move(boundary: "start" | "end", value: number) {
    setSelection((current) =>
      moveBuilderBoundary(
        current,
        boundary,
        Math.min(source.points.length - 1, value),
      ),
    );
  }
  async function save() {
    if (title.trim()) await create.save(builderCrop(source, title, selection));
  }
  return {
    title,
    setTitle,
    selection,
    move,
    save,
    mutation: create.mutation,
    points,
  };
}
