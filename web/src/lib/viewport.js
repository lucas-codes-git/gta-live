export function isInViewport(vehicle, bounds) {
  if (!bounds || vehicle.lat < bounds.south || vehicle.lat > bounds.north) return false;

  const span = bounds.east - bounds.west;
  if (Math.abs(span) >= 360) return true;

  // Bounds can cross the date line or span a wrapped world.
  const width = ((span % 360) + 360) % 360;
  const offset = (((vehicle.lon - bounds.west) % 360) + 360) % 360;
  return offset <= width;
}
