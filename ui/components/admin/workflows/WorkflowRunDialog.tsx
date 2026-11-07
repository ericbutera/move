"use client";

import { useApi } from "@/lib/useApi";
import { handleApiError } from "@/lib/apiErrors";
import type { WorkflowReference } from "@/lib/workflowRuns";
import Modal from "../../ui/Modal";
import QueryFeedback from "../../ui/QueryFeedback";
import RefreshButton from "../../ui/RefreshButton";
import WorkflowRunContent from "./WorkflowRunContent";

type Props = {
  run: WorkflowReference;
  onSelect: (run: WorkflowReference) => void;
  onClose: () => void;
};

export default function WorkflowRunDialog({ run, onSelect, onClose }: Props) {
  const api = useApi();
  const query = api.useQuery(
    "get",
    "/admin/workflows/{workflow_id}/runs/{run_id}",
    { params: { path: run } },
  );
  const error =
    handleApiError(query.error).message ?? "The run could not be loaded.";
  return (
    <Modal title="Workflow run" disabled={false} onClose={onClose}>
      <QueryFeedback
        query={query}
        pendingLabel="Loading run…"
        errorLabel={error}
      />
      {query.data && (
        <WorkflowRunContent run={query.data} onSelect={onSelect} />
      )}
      <div className="modal-action">
        <RefreshButton
          loading={query.isFetching}
          onRefresh={() => void query.refetch()}
        />
        <button type="button" className="btn" onClick={onClose}>
          Close
        </button>
      </div>
    </Modal>
  );
}
