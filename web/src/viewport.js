export function isInViewport(vehicle, bounds) {
  if (!bounds || vehicle.lat < bounds.south || vehicle.lat > bounds.north) return false;

  const span = bounds.east - bounds.west;
  if (Math.abs(span) >= 360) return true;

  // Map bounds can cross the date line or extend into another wrapped world.
  const width = ((span % 360) + 360) % 360;
  const offset = (((vehicle.lon - bounds.west) % 360) + 360) % 360;
  return offset <= width;
}
