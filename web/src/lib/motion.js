export const motionDuration = 8000;

export function positionAt(transition, now) {
  const progress = Math.max(0, Math.min(1, (now - transition.started) / motionDuration));
  const longitudeDelta = ((transition.to.lon - transition.from.lon + 540) % 360) - 180;
  const lon = ((transition.from.lon + longitudeDelta * progress + 540) % 360) - 180;
  return { lat: transition.from.lat + (transition.to.lat - transition.from.lat) * progress, lon };
}

export function updateTransitions(previous, vehicles, now, reducedMotion) {
  const next = new Map();
  for (const vehicle of vehicles) {
    const old = previous.get(vehicle.id);
    const target = { lat: vehicle.lat, lon: vehicle.lon };
    if (reducedMotion || !old) {
      next.set(vehicle.id, { from: target, to: target, started: now - motionDuration });
    } else if (old.to.lat !== target.lat || old.to.lon !== target.lon) {
      next.set(vehicle.id, { from: positionAt(old, now), to: target, started: now });
    } else {
      next.set(vehicle.id, old);
    }
  }
  return next;
}

export function animatedVehicles(vehicles, transitions, now) {
  return vehicles.map((vehicle) => {
    const transition = transitions.get(vehicle.id);
    if (!transition || now >= transition.started + motionDuration) return vehicle;
    return { ...vehicle, ...positionAt(transition, now) };
  });
}
