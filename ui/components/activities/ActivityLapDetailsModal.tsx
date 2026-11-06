"use client";
import type { ActivityLap } from "@/lib/activityAnalysis";
import Modal from "../ui/Modal";
import ActivityLapDetails from "./ActivityLapDetails";
type Props = { lap: ActivityLap; onClose: () => void };
export default function ActivityLapDetailsModal({ lap, onClose }: Props) {
  return (
    <Modal
      title={`Lap ${lap.lap_index + 1}: ${lap.title}`}
      disabled={false}
      onClose={onClose}
    >
      <ActivityLapDetails lap={lap} />
      <div className="modal-action">
        <button type="button" className="btn" onClick={onClose}>
          Close
        </button>
      </div>
    </Modal>
  );
}
