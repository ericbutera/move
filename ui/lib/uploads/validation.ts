export const ACTIVITY_SIZE_LIMIT = 50_000_000;

export function validateActivity(file: File) {
  if (
    !/\.(fit|tcx|gpx)$/i.test(file.name) ||
    !file.size ||
    file.size >= ACTIVITY_SIZE_LIMIT
  )
    throw new Error(
      "Choose a nonempty FIT, TCX or GPX activity smaller than 50 MB.",
    );
}
