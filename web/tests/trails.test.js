import { test } from "node:test";
import assert from "node:assert/strict";
import { displayedTrailFeatures, trailFeatures, updateTrails } from "../src/lib/trails.js";
import { animatedVehicles, positionAt, updateTransitions } from "../src/lib/motion.js";

test("trails retain distinct displayed positions for at most 15 minutes", () => {
  const vehicle = { id: "plane", lat: 1, lon: 2 };
  let trails = updateTrails(new Map(), [vehicle], 0);
  trails = updateTrails(trails, [vehicle], 1000);
  assert.equal(trails.get("plane").points.length, 1);
  trails = updateTrails(trails, [{ ...vehicle, lon: 3 }], 2000);
  assert.deepEqual(trailFeatures(trails.get("plane").points).features[0].geometry.coordinates, [[2, 1], [3, 1]]);
  trails = updateTrails(trails, [{ ...vehicle, lon: 4 }], 900001);
  assert.deepEqual(trails.get("plane").points.map((point) => point.lon), [3, 4]);
  assert.equal(updateTrails(trails, [], 900002).size, 0);
});

test("unchanged retained positions do not become new trail points after expiry", () => {
  const vehicles = [{ id: "x", lat: 1, lon: 2 }];
  let trails = updateTrails(new Map(), vehicles, 0);
  trails = updateTrails(trails, vehicles, 900001);
  trails = updateTrails(trails, vehicles, 900002);
  assert.deepEqual(trails.get("x").points, []);
});

test("trails do not draw across the world at the date line", () => {
  const features = trailFeatures([{ lon: 178, lat: 0 }, { lon: 179, lat: 1 }, { lon: -179, lat: 2 }, { lon: -178, lat: 3 }]);
  assert.deepEqual(features.features.map((feature) => feature.geometry.coordinates), [[[178, 0], [179, 1]], [[-179, 2], [-178, 3]]]);
});

test("trail ends at the displayed plane through movement and early retargeting", () => {
  const first = { id: "x", lat: 0, lon: 0 };
  const target = { ...first, lon: 8 };
  let transitions = updateTransitions(new Map(), [first], 0, false);
  let trails = updateTrails(new Map(), [first], 0);
  transitions = updateTransitions(transitions, [target], 0, false);
  const midpoint = animatedVehicles([target], transitions, 4000)[0];
  assert.deepEqual(displayedTrailFeatures(trails.get("x").points, midpoint, 4000).features[0].geometry.coordinates, [[0, 0], [4, 0]]);

  const next = { ...target, lat: 8 };
  const displayed = { ...next, ...positionAt(transitions.get("x"), 7000) };
  trails = updateTrails(trails, [displayed], 7000);
  transitions = updateTransitions(transitions, [next], 7000, false);
  const retargeted = animatedVehicles([next], transitions, 11000)[0];
  assert.deepEqual(displayedTrailFeatures(trails.get("x").points, retargeted, 11000).features[0].geometry.coordinates, [[0, 0], [7, 0], [7.5, 4]]);
  assert.deepEqual(displayedTrailFeatures(trails.get("x").points, undefined, 11000).features, []);
  assert.deepEqual(displayedTrailFeatures(trails.get("x").points, retargeted, 910000).features, []);
});
