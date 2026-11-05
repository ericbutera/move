import { formatDateTime } from "@/lib/dateFormatting";
import type { HeartRateProfile } from "@/lib/useHeartRateProfiles";

type Props = {
  profiles: HeartRateProfile[];
  onSelect: (profile: HeartRateProfile) => void;
};

export default function HeartRateProfileHistory({ profiles, onSelect }: Props) {
  if (!profiles.length)
    return <p>No heart-rate thresholds have been configured.</p>;
  return (
    <div className="overflow-x-auto">
      <table className="table">
        <thead>
          <tr>
            <th>Effective UTC date</th>
            <th>Ceilings (bpm)</th>
            <th>Action</th>
          </tr>
        </thead>
        <tbody>
          {profiles.map((profile) => (
            <tr key={profile.effective_date}>
              <th scope="row">{formatDateTime(profile.effective_date)}</th>
              <td>
                {profile.ceilings_bpm.length
                  ? profile.ceilings_bpm.join(" / ")
                  : "Disabled"}
              </td>
              <td>
                <button
                  className="btn btn-ghost btn-sm"
                  type="button"
                  onClick={() => onSelect(profile)}
                >
                  Edit
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
