import test from "node:test";
import assert from "node:assert/strict";
import { isInViewport } from "../src/lib/viewport.js";

test("viewport membership follows pan and zoom bounds, including edges", () => {
  const pearson = { lat: 43.6777, lon: -79.6248 };
  assert.equal(isInViewport(pearson, null), false);
  assert.equal(isInViewport(pearson, { west: -80, east: -79, south: 43, north: 44 }), true);
  assert.equal(isInViewport(pearson, { west: -79.5, east: -79, south: 43, north: 44 }), false);
  assert.equal(isInViewport(pearson, { west: -80, east: -79, south: 44, north: 45 }), false);
  assert.equal(
    isInViewport(pearson, { west: pearson.lon, east: -79, south: 43, north: pearson.lat }),
    true,
  );
});

test("viewport membership supports date-line crossings and wrapped worlds", () => {
  const crossing = { west: 170, east: -170, south: -10, north: 10 };
  assert.equal(isInViewport({ lat: 0, lon: 179 }, crossing), true);
  assert.equal(isInViewport({ lat: 0, lon: -179 }, crossing), true);
  assert.equal(isInViewport({ lat: 0, lon: 0 }, crossing), false);
  assert.equal(
    isInViewport({ lat: 0, lon: -179 }, { ...crossing, west: 170, east: 190 }),
    true,
  );
  assert.equal(
    isInViewport({ lat: 0, lon: 179 }, { ...crossing, west: -200, east: -160 }),
    true,
  );
  assert.equal(
    isInViewport({ lat: 0, lon: -79 }, { ...crossing, west: -190, east: 190 }),
    true,
  );
});
