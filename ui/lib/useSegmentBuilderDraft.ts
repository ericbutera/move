"use client";
import { useMemo, useState } from "react";
import { useSaveSegmentCrop } from "./useSaveSegmentCrop";
import {
  initialBuilderSelection,
  builderCrop,
  moveBuilderBoundary,
  selectedBuilderPoints,
  type BuilderSource,
} from "./segmentBuilder";
export function useSegmentBuilderDraft(source: BuilderSource) {
  const [title, setTitle] = useState(
    source.edit?.title ?? source.title.slice(0, 240) + " segment",
  );
  const [selection, setSelection] = useState(() =>
    initialBuilderSelection(source),
  );
  const create = useSaveSegmentCrop(source);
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
