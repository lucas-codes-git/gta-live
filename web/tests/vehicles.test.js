import test from "node:test";
import assert from "node:assert/strict";
import { validVehicle, isStale, observationAge, kindLabel, matchesTtcKind, nextCheckLabel, sourceName, vehicleIcon, altitudeLabel, ttcReport } from "../src/lib/vehicles.js";
import { vehicleFeatures } from "../src/lib/map-features.js";

const vehicle = { id: "ttc:3640", source: "ttc", kind: "bus", label: "52 Lawrence West", lat: 43.68, lon: -79.62, speedKmh: 0, trackDeg: 0 };

test("map features preserve vehicle identity, style, selection, and staleness", () => {
  const now = Date.parse("2026-12-09T18:02:01Z");
  const plane = { ...vehicle, id: "adsb:abc", source: "adsb", kind: "plane", trackDeg: 0, observedAt: "2026-12-09T18:00:00Z" };
  const unknown = { ...vehicle, id: "ttc:unknown", kind: "transit", trackDeg: null };
  const collection = vehicleFeatures([plane, unknown], plane.id, now);
  assert.equal(collection.type, "FeatureCollection");
  assert.deepEqual(collection.features[0].geometry.coordinates, [-79.62, 43.68]);
  assert.deepEqual(collection.features[0].properties, {
    id: plane.id, icon: "gta-adsb-plane", plane: true, track: 0, hasTrack: true, selected: true, stale: true,
  });
  assert.deepEqual(collection.features[1].properties, {
    id: unknown.id, icon: "gta-ttc-locate", plane: false, track: 0, hasTrack: false, selected: false, stale: false,
  });
});

test("aircraft altitude preserves zero and ground reports while rejecting invalid optional fields", () => {
  const plane = { ...vehicle, source: "adsb", kind: "plane", altitudeFt: 0, altitudeSource: "barometric" };
  assert.equal(validVehicle(plane), true);
  assert.equal(altitudeLabel(plane), "0 ft");
  assert.equal(altitudeLabel({ ...plane, altitudeFt: -150 }), "-150 ft");
  assert.equal(altitudeLabel({ ...plane, onGround: true, altitudeFt: undefined }), "On ground");
  assert.equal(altitudeLabel(vehicle), "Unavailable");
  for (const fields of [{ altitudeFt: NaN }, { altitudeFt: "12000" }, { altitudeSource: "unknown" }, { onGround: "yes" }]) {
    assert.equal(validVehicle({ ...plane, ...fields }), false);
  }
});

test("MiWay buses support absent speed, observation ageing, and independent TTC filters", () => {
  const bus = { ...vehicle, id: "miway:2110", source: "miway", label: "10 Bristol · 1010", speedKmh: null, observedAt: "2026-12-09T20:00:00Z" };
  assert.equal(validVehicle(bus), true);
  assert.equal(sourceName(bus.source), "MiWay");
  assert.equal(vehicleIcon(bus), "bus");
  assert.equal(matchesTtcKind(bus, "bus"), false);
  assert.equal(isStale(bus, Date.parse(bus.observedAt) + 121000), true);
});

test("refresh countdown rounds up and waits honestly when a check is due or in flight", () => {
  assert.equal(nextCheckLabel(21000, 1000), "Next check in 20s");
  assert.equal(nextCheckLabel(21000, 20001), "Next check in 1s");
  assert.equal(nextCheckLabel(21000, 21000), "Checking for updates…");
  assert.equal(nextCheckLabel(21000, 25000), "Checking for updates…");
  assert.equal(nextCheckLabel(null, 1000), "Checking for updates…");
  assert.equal(nextCheckLabel(undefined, 1000), "Refresh timing unavailable");
  assert.equal(nextCheckLabel("2026-12-09T18:00:20Z", Date.parse("2026-12-09T18:00:00Z")), "Next check in 20s");
});

test("transit API validation preserves optional data and rejects invalid metadata", () => {
  assert.equal(validVehicle(vehicle), true);
  assert.equal(validVehicle({ ...vehicle, destination: "Towards Lawrence", observedAt: "2026-12-09T18:00:00Z" }), true);
  for (const fields of [{ destination: {} }, { observedAt: "invalid" }, { lat: 91 }, { speedKmh: -1 }, { trackDeg: 360 }]) {
    assert.equal(validVehicle({ ...vehicle, ...fields }), false);
  }
  assert.equal(kindLabel({ ...vehicle, kind: "transit" }), "Transit vehicle");
});

test("only known observation timestamps fade after 120 seconds", () => {
  const observed = { ...vehicle, observedAt: "2026-12-09T18:00:00Z" };
  const start = Date.parse(observed.observedAt);
  assert.equal(isStale(observed, start + 120000), false);
  assert.equal(isStale(observed, start + 121000), true);
  assert.equal(isStale(vehicle, start + 999999), false);
  assert.equal(observationAge(vehicle, start), null);
  assert.equal(observationAge(observed, start + 35000), 35);
});

test("TTC reports distinguish reported movement and stops from uncertain current movement", () => {
  const observed = { ...vehicle, observedAt: "2026-12-09T18:00:00Z", stopStatus: "stopped_at" };
  const start = Date.parse(observed.observedAt);
  assert.deepEqual(ttcReport(observed, start + 71000), {
    movement: "Last reported stationary",
    stop: "Last reported at a transit stop",
    observation: "Observed 71s ago",
    notice: "Reported state, not a live stop confirmation.",
  });
  assert.equal(ttcReport(observed, start + 120000).notice, "Reported state, not a live stop confirmation.");
  assert.equal(ttcReport(observed, start + 121000).notice, "Awaiting a newer observation; current movement unknown.");
  assert.equal(ttcReport({ ...observed, speedKmh: 0.1, stopStatus: "in_transit_to" }, start).movement, "Last reported moving");
  assert.equal(ttcReport({ ...observed, speedKmh: null }, start).movement, "Movement not reported");
  assert.equal(ttcReport({ ...observed, stopStatus: "incoming_at" }, start).stop, "Last reported approaching a transit stop");
  assert.equal(ttcReport({ ...observed, stopStatus: "in_transit_to" }, start).stop, "Last reported en route to next stop");
  assert.equal(ttcReport(vehicle, start).stop, null);
  assert.equal(ttcReport(vehicle, start).notice, "Observation time uncertain; current movement unknown.");
  assert.equal(ttcReport(observed, start - 1000).notice, "Observation time uncertain; current movement unknown.");
  assert.equal(validVehicle(observed), true);
  for (const stopStatus of ["incoming_at", "in_transit_to"]) {
    assert.equal(validVehicle({ ...observed, stopStatus }), true);
  }
  for (const stopStatus of ["stopped", 1, {}]) {
    assert.equal(validVehicle({ ...observed, stopStatus }), false);
  }
});

test("TTC type filters are disjoint and keep unmatched modes unclassified", () => {
  const vehicles = [
    vehicle,
    { ...vehicle, id: "ttc:4523", kind: "streetcar" },
    { ...vehicle, id: "ttc:unknown", kind: "transit" },
    { ...vehicle, id: "ttc:unrecognized", kind: "other" },
    { ...vehicle, id: "miway:1", source: "miway" },
    { ...vehicle, id: "adsb:1", source: "adsb", kind: "plane" },
  ];
  assert.deepEqual(vehicles.filter((v) => matchesTtcKind(v, "bus")).map((v) => v.id), ["ttc:3640"]);
  assert.deepEqual(vehicles.filter((v) => matchesTtcKind(v, "streetcar")).map((v) => v.id), ["ttc:4523"]);
  assert.deepEqual(vehicles.filter((v) => matchesTtcKind(v, "transit")).map((v) => v.id), ["ttc:unknown", "ttc:unrecognized"]);
  assert.deepEqual(vehicles.filter((v) => matchesTtcKind(v, "subway")), []);
});
