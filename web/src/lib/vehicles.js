export function validVehicle(vehicle) {
  return (
    vehicle !== null &&
    typeof vehicle === "object" &&
    ["id", "label", "source", "kind"].every((key) => typeof vehicle[key] === "string") &&
    Number.isFinite(vehicle.lat) && vehicle.lat >= -90 && vehicle.lat <= 90 &&
    Number.isFinite(vehicle.lon) && vehicle.lon >= -180 && vehicle.lon <= 180 &&
    (vehicle.speedKmh === null || (Number.isFinite(vehicle.speedKmh) && vehicle.speedKmh >= 0)) &&
    (vehicle.trackDeg == null || (Number.isFinite(vehicle.trackDeg) && vehicle.trackDeg >= 0 && vehicle.trackDeg < 360)) &&
    (vehicle.altitudeFt == null || Number.isFinite(vehicle.altitudeFt)) &&
    (vehicle.altitudeSource == null || ["barometric", "geometric"].includes(vehicle.altitudeSource)) &&
    (vehicle.onGround == null || typeof vehicle.onGround === "boolean") &&
    (vehicle.stopStatus == null || ["incoming_at", "stopped_at", "in_transit_to"].includes(vehicle.stopStatus)) &&
    ["routeId", "routeName", "destination"].every((key) => vehicle[key] == null || typeof vehicle[key] === "string") &&
    (vehicle.observedAt == null || (typeof vehicle.observedAt === "string" && Number.isFinite(Date.parse(vehicle.observedAt))))
  );
}

export function kindLabel(vehicle) {
  return { plane: "Aircraft", bus: "Bus", streetcar: "Streetcar" }[vehicle.kind] ?? "Transit vehicle";
}

export function altitudeLabel(vehicle) {
  if (vehicle.onGround) return "On ground";
  return vehicle.altitudeFt == null ? "Unavailable" : `${Math.round(vehicle.altitudeFt).toLocaleString()} ft`;
}

export function vehicleIcon(vehicle) {
  return { plane: "plane", bus: "bus", streetcar: "train" }[vehicle.kind] ?? "locate";
}

export function matchesTtcKind(vehicle, kind) {
  if (vehicle.source !== "ttc") return false;
  const classifiedKind = ["bus", "streetcar"].includes(vehicle.kind) ? vehicle.kind : "transit";
  return classifiedKind === kind;
}

export function sourceName(source) {
  return { adsb: "ADS-B", ttc: "TTC", miway: "MiWay" }[source] ?? source;
}

export function observationAge(vehicle, now) {
  return vehicle.observedAt == null ? null : Math.floor((now - Date.parse(vehicle.observedAt)) / 1000);
}

export function isStale(vehicle, now) {
  const age = observationAge(vehicle, now);
  return age !== null && age > 120;
}

export function speedLabel(speed) {
  return speed === null ? "Unavailable" : `${Math.round(speed).toLocaleString()} km/h`;
}

export function observationLabel(vehicle, now) {
  const age = observationAge(vehicle, now);
  if (age === null) return "Observation age unavailable";
  if (age < 0) return "Observation clock is ahead";
  return `Observed ${age}s ago${isStale(vehicle, now) ? " · stale" : ""}`;
}

export function ttcReport(vehicle, now) {
  const age = observationAge(vehicle, now);
  return {
    movement: vehicle.speedKmh == null ? "Movement not reported"
      : vehicle.speedKmh === 0 ? "Last reported stationary" : "Last reported moving",
    stop: {
      incoming_at: "Last reported approaching a transit stop",
      stopped_at: "Last reported at a transit stop",
      in_transit_to: "Last reported en route to next stop",
    }[vehicle.stopStatus] ?? null,
    observation: observationLabel(vehicle, now),
    notice: age === null || age < 0 ? "Observation time uncertain; current movement unknown."
      : isStale(vehicle, now) ? "Awaiting a newer observation; current movement unknown."
      : "Reported state, not a live stop confirmation.",
  };
}

export function nextCheckLabel(deadline, now) {
  if (deadline === undefined) return "Refresh timing unavailable";
  const due = typeof deadline === "string" ? Date.parse(deadline) : deadline;
  if (due === null || due <= now) return "Checking for updates…";
  return `Next check in ${Math.ceil((due - now) / 1000)}s`;
}
