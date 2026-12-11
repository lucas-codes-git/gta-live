<script>
  import { onMount } from "svelte";
  import Icon from "./Icon.svelte";
  import { isInViewport } from "../lib/viewport.js";

  let { query, viewport, mapReady, bikesEnabled, onToggleBikes, onStations, onStationSelect, onWeather } = $props();
  let stations = $state([]);
  let bikeStatus = $state(null);
  let bikeError = $state("");

  const listedStations = $derived(stations.filter((station) =>
    (!mapReady || isInViewport(station, viewport)) &&
    station.name.toLowerCase().includes(query.trim().toLowerCase()),
  ));

  function validStatus(status) {
    return status && typeof status.source === "string" &&
      (status.error == null || typeof status.error === "string") &&
      (status.warning == null || typeof status.warning === "string");
  }

  function validStation(station) {
    return station && typeof station.id === "string" && station.id.length > 0 &&
      typeof station.name === "string" && Number.isFinite(station.lat) && Math.abs(station.lat) <= 90 &&
      Number.isFinite(station.lon) && Math.abs(station.lon) <= 180 &&
      Number.isInteger(station.bikes) && station.bikes >= 0 &&
      Number.isInteger(station.docks) && station.docks >= 0 &&
      (station.reportedAt == null || Number.isFinite(Date.parse(station.reportedAt))) &&
      (station.renting == null || typeof station.renting === "boolean") &&
      (station.returning == null || typeof station.returning === "boolean");
  }

  function validWeather(item) {
    return item && typeof item.station === "string" && typeof item.condition === "string" &&
      (item.temperature === null || Number.isFinite(item.temperature)) &&
      (item.windKmh === null || (Number.isFinite(item.windKmh) && item.windKmh >= 0)) &&
      typeof item.observedAt === "string" && Number.isFinite(Date.parse(item.observedAt));
  }

  onMount(() => {
    let destroyed = false;
    let timer;
    let controller;

    async function read(url, valid, update, fail) {
      try {
        const response = await fetch(url, { signal: controller.signal, cache: "no-store" });
        if (!response.ok) throw new Error(`HTTP ${response.status}`);
        const result = await response.json();
        if (!result || !validStatus(result.status) || (result.data !== null && (!Array.isArray(result.data) || !result.data.every(valid) ||
          (url === "/api/bikes" && new Set(result.data.map((station) => station.id)).size !== result.data.length)))) {
          throw new Error("Unexpected response format");
        }
        if (!destroyed) update(result);
      } catch (error) {
        if (destroyed) return;
        console.error(`Loading ${url} failed`, error);
        fail(`${error.message}. Retrying automatically.`);
      }
    }

    async function refresh() {
      controller = new AbortController();
      const timeout = setTimeout(() => controller.abort(), 10000);
      await Promise.all([
        read("/api/bikes", validStation, (result) => {
          bikeStatus = result.status;
          if (result.data !== null) {
            stations = result.data;
            onStations(stations);
          }
          bikeError = "";
        }, (error) => (bikeError = error)),
        read("/api/weather", validWeather, (result) => {
          onWeather(result.data, result.status, "");
        }, (error) => onWeather(null, null, error)),
      ]);
      clearTimeout(timeout);
      if (!destroyed) timer = setTimeout(refresh, 30000);
    }
    refresh();
    return () => {
      destroyed = true;
      controller?.abort();
      clearTimeout(timer);
    };
  });
</script>

<section class="supplemental" aria-label="Bike Share stations">
  <label class="layer-row" style:--layer-color="var(--teal)">
    <span class="layer-icon"><Icon name="bike" size={16} /></span>
    <span class="layer-name">Bike Share stations</span>
    <span class="layer-count">{stations.length}</span>
    <input type="checkbox" role="switch" aria-label="Show Bike Share stations" checked={bikesEnabled} onchange={(event) => onToggleBikes(event.currentTarget.checked)} />
    <span class="switch-track" aria-hidden="true"></span>
  </label>
  {#if bikeError || bikeStatus?.error || bikeStatus?.warning}
    <p class="supplemental-status" role="status">{bikeError || bikeStatus?.error || bikeStatus?.warning}{bikeStatus?.lastSuccess ? " Last successful data retained." : ""}</p>
  {/if}
  {#if bikesEnabled}
    <div class="station-list" aria-label="Bike stations in view">
      {#each listedStations.slice(0, 20) as station (station.id)}
        <button class="station-row" onclick={() => onStationSelect(station)}><span>{station.name}</span><small>{station.bikes} bikes · {station.docks} docks</small></button>
      {:else}
        <p class="supplemental-status">{stations.length ? "No bike stations in this view." : "Waiting for bike station data."}</p>
      {/each}
      {#if listedStations.length > 20}<p class="supplemental-status">Showing 20 of {listedStations.length} stations in view.</p>{/if}
    </div>
  {/if}
</section>

