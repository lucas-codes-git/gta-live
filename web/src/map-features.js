import { isStale, vehicleIcon } from "./vehicles.js";

const sources = new Set(["adsb", "ttc", "miway", "go", "up"]);

export function vehicleFeatures(vehicles, selectedId, now) {
  return {
    type: "FeatureCollection",
    features: vehicles.map((vehicle) => ({
      type: "Feature",
      id: vehicle.id,
      geometry: { type: "Point", coordinates: [vehicle.lon, vehicle.lat] },
      properties: {
        id: vehicle.id,
        icon: `gta-${sources.has(vehicle.source) ? vehicle.source : "other"}-${vehicleIcon(vehicle)}`,
        plane: vehicle.kind === "plane",
        track: vehicle.trackDeg ?? 0,
        hasTrack: vehicle.trackDeg != null,
        selected: vehicle.id === selectedId,
        stale: isStale(vehicle, now),
      },
    })),
  };
}
