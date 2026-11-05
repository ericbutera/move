const LOCATION_OPTIONS: PositionOptions = {
  enableHighAccuracy: false,
  maximumAge: 300_000,
  timeout: 10_000,
};
export async function currentMapLocation(
  signal: AbortSignal,
): Promise<[number, number]> {
  signal.throwIfAborted();
  const position = await new Promise<GeolocationPosition>((resolve, reject) => {
    if (!navigator.geolocation) {
      reject(new Error("Location is not available in this browser."));
      return;
    }
    navigator.geolocation.getCurrentPosition(resolve, reject, LOCATION_OPTIONS);
  });
  signal.throwIfAborted();
  return [position.coords.longitude, position.coords.latitude];
}
