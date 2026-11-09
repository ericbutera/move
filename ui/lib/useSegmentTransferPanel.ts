"use client";
import {
  downloadCollection,
  importEntries,
  parseCollection,
  selectedEntries,
} from "./segmentTransfer";
import { useSegmentTransfer } from "./useSegmentTransfer";
import { useSegmentTransferSelection } from "./useSegmentTransferSelection";
import { useSegmentRegeneration } from "./useSegmentRegeneration";
import { useSegmentTransferTask } from "./useSegmentTransferTask";

type PanelContext = {
  kind: "export" | "import";
  api: ReturnType<typeof useSegmentTransfer>;
  selection: ReturnType<typeof useSegmentTransferSelection>;
  task: ReturnType<typeof useSegmentTransferTask>;
};
async function fileEntries(file: File) {
  if (file.size > 100 * 1024 * 1024)
    throw new Error(
      "Choose a collection smaller than 100 MiB. Export fewer segments per file.",
    );
  return parseCollection(await file.text());
}
function openFile(context: PanelContext, file: File) {
  return context.task.run(async () => {
    context.selection.replaceEntries([]);
    context.selection.replaceEntries(await fileEntries(file));
  });
}
function changeOwner(context: PanelContext, owner: string) {
  context.selection.changeOwner(owner);
  context.task.setResult(undefined);
}
function action(context: PanelContext, all: boolean) {
  const { selection, task, api } = context;
  const entries = all
    ? selection.entries
    : selectedEntries(selection.entries, selection.selected);
  if (context.kind === "export") {
    downloadCollection(entries);
    return;
  }
  void task.run(async () => {
    await importEntries(
      entries,
      (entry) => api.save(selection.owner, entry),
      task.setResult,
    );
  });
}
export function useSegmentTransferPanel(kind: "export" | "import") {
  const api = useSegmentTransfer();
  const selection = useSegmentTransferSelection(kind);
  const task = useSegmentTransferTask();
  const regeneration = useSegmentRegeneration(selection.owner);
  const context = { kind, api, selection, task };
  const load = () =>
    task.run(async () =>
      selection.replaceEntries(await api.load(selection.owner)),
    );
  return {
    ...selection,
    ...task,
    kind,
    pending: task.pending || regeneration.mutation.isPending,
    regeneration: regeneration.mutation,
    regenerate: () =>
      regeneration.queue(
        selectedEntries(selection.entries, selection.selected).map(
          (entry) => entry.key ?? "",
        ),
      ),
    users: api.users,
    load,
    changeOwner: (owner: string) => {
      changeOwner(context, owner);
      regeneration.mutation.reset();
    },
    openFile: (file: File) => openFile(context, file),
    action: (all: boolean) => action(context, all),
  };
}
export type TransferPanel = ReturnType<typeof useSegmentTransferPanel>;
