import { test } from "node:test";
import assert from "node:assert/strict";
import { animatedVehicles, motionDuration, updateTransitions } from "../src/lib/motion.js";

test("positions animate between observations, without restarting on identical updates", () => {
  const first = [{ id: "plane", lat: 10, lon: 20 }];
  const second = [{ id: "plane", lat: 12, lon: 22 }];
  let transitions = updateTransitions(new Map(), first, 0, false);
  transitions = updateTransitions(transitions, second, 100, false);
  assert.deepEqual(animatedVehicles(second, transitions, 4100)[0], { id: "plane", lat: 11, lon: 21 });
  transitions = updateTransitions(transitions, second, 4100, false);
  assert.ok(animatedVehicles(second, transitions, 8099)[0].lat < 12);
  assert.deepEqual(animatedVehicles(second, transitions, 100 + motionDuration)[0], second[0]);
});

test("retargeting continues from the displayed position and reduced motion snaps", () => {
  let transitions = updateTransitions(new Map(), [{ id: "x", lat: 0, lon: 179 }], 0, false);
  transitions = updateTransitions(transitions, [{ id: "x", lat: 2, lon: -179 }], 0, false);
  const mid = animatedVehicles([{ id: "x", lat: 2, lon: -179 }], transitions, 4000)[0];
  assert.equal(Math.abs(mid.lon), 180);
  transitions = updateTransitions(transitions, [{ id: "x", lat: 4, lon: -178 }], 4000, false);
  assert.equal(animatedVehicles([{ id: "x", lat: 4, lon: -178 }], transitions, 4000)[0].lat, 1);
  transitions = updateTransitions(transitions, [{ id: "x", lat: 4, lon: -178 }], 4000, true);
  assert.equal(animatedVehicles([{ id: "x", lat: 4, lon: -178 }], transitions, 4000)[0].lat, 4);
  assert.equal(updateTransitions(transitions, [], 4000, false).size, 0);
});
