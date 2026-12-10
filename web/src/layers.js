export const layers = [
  { source: "adsb", name: "Aircraft", icon: "plane", color: "var(--aircraft)", connected: true },
  { source: "ttc", name: "TTC", icon: "bus", color: "var(--ttc)", connected: true },
  { source: "go", name: "GO Transit", icon: "train", color: "var(--go)", connected: false },
  { source: "up", name: "UP Express", icon: "train", color: "var(--up)", connected: false },
  { source: "miway", name: "MiWay", icon: "bus", color: "var(--miway)", connected: true },
];

export const ttcTypes = [
  { kind: "bus", name: "Bus", icon: "bus", connected: true },
  { kind: "streetcar", name: "Streetcar", icon: "train", connected: true },
  { kind: "transit", name: "Unclassified", icon: "locate", connected: true },
  { kind: "subway", name: "Subway", icon: "subway", connected: false },
];

export function vehicleColor(vehicle) {
  return layers.find((layer) => layer.source === vehicle.source)?.color ?? "var(--teal)";
}
