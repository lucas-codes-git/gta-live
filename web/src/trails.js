const trailAge = 15 * 60 * 1000;
const maxPoints = 120;

export function updateTrails(previous, vehicles, now) {
  const next = new Map();
  for (const vehicle of vehicles) {
    const old = previous.get(vehicle.id);
    const points = (old?.points ?? []).filter((point) => point.time > now - trailAge);
    const last = old?.last;
    if (!last || last.lat !== vehicle.lat || last.lon !== vehicle.lon) {
      points.push({ lat: vehicle.lat, lon: vehicle.lon, time: now });
    }
    next.set(vehicle.id, { points: points.slice(-maxPoints), last: { lat: vehicle.lat, lon: vehicle.lon } });
  }
  return next;
}

export function trailFeatures(points) {
  const segments = [];
  let segment = [];
  for (const point of points) {
    if (segment.length && Math.abs(point.lon - segment.at(-1)[0]) > 180) {
      if (segment.length > 1) segments.push(segment);
      segment = [];
    }
    segment.push([point.lon, point.lat]);
  }
  if (segment.length > 1) segments.push(segment);
  return {
    type: "FeatureCollection",
    features: segments.map((coordinates) => ({
      type: "Feature",
      properties: {},
      geometry: { type: "LineString", coordinates },
    })),
  };
}

export function displayedTrailFeatures(points, vehicle, now) {
  if (!vehicle) return trailFeatures([]);
  const history = points.filter((point) => point.time > now - trailAge);
  const last = history.at(-1);
  if (!last || last.lat !== vehicle.lat || last.lon !== vehicle.lon) {
    history.push({ lat: vehicle.lat, lon: vehicle.lon });
  }
  return trailFeatures(history);
}
