import type { components } from "@/lib/openapi";
type Failure = components["schemas"]["UserReprocessError"];
export default function UserReprocessErrors({ errors }: { errors: Failure[] }) {
  if (!errors.length) return null;
  return (
    <div>
      <p>First {errors.length} failures:</p>
      <ul className="space-y-2">
        {errors.map((error) => (
          <li key={error.activity_id} className="break-all text-sm">
            {error.activity_id}: {error.message}
          </li>
        ))}
      </ul>
    </div>
  );
}
