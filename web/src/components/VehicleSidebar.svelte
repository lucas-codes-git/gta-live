<script>
  import Icon from "../Icon.svelte";
  import LayerControls from "./LayerControls.svelte";
  import FeedStatus from "./FeedStatus.svelte";
  import Supplemental from "./Supplemental.svelte";
  import { vehicleColor } from "../layers.js";
  import { kindLabel, vehicleIcon, sourceName, isStale } from "../vehicles.js";

  let {
    query = $bindable(""), collapsed, searching, listedVehicles, selectedId, mapReady,
    enabledSources, enabledTtcKinds, loading, requestError, sourceStatuses,
    vehicleCount, visibleCount, now, lastReceived, responseAge, liveConnected,
    inViewCount, onToggleLayer, onToggleTtcKind, onSelect, onFit,
    viewport, bikesEnabled, onToggleBikes, onStations, onStationSelect, onWeather,
  } = $props();
  let searchInput;

  export function focusSearch() {
    searchInput?.focus();
  }
</script>

<aside id="aircraft-sidebar" class="sidebar panel" class:collapsed inert={collapsed} aria-label="Layers and vehicle explorer">
  <label class="search">
    <Icon name="search" size={17} />
    <span class="sr-only">Search vehicles by callsign, route, destination or identifier</span>
    <input bind:this={searchInput} type="search" bind:value={query} placeholder="Route or callsign" />
    <kbd>⌘ K</kbd>
  </label>

  <LayerControls {enabledSources} {enabledTtcKinds} {mapReady} {inViewCount} {onToggleLayer} {onToggleTtcKind} />
  <Supplemental {query} {viewport} {mapReady} {bikesEnabled} {onToggleBikes} {onStations} {onStationSelect} {onWeather} />

  {#if requestError}
    <div class="request-warning" role="alert">
      <strong>Unable to refresh positions</strong>
      <span>{requestError} Last received positions remain visible.</span>
    </div>
  {/if}
  {#each sourceStatuses.filter((status) => status.error || status.warning) as status (status.source)}
    <div class="request-warning" role="alert">
      <strong>{sourceName(status.source)} {status.error ? "refresh failed" : "data notice"}</strong>
      <span>{status.error || status.warning}{status.error && status.lastSuccess ? " Last received positions remain visible." : ""}</span>
    </div>
  {/each}

  <section class="fleet" aria-label={searching ? "Vehicle search results" : "Vehicles in view"}>
    <div class="fleet-heading">
      <div class="section-caption"><h2>{searching ? "Search results" : mapReady ? "In view" : "Available vehicles"}</h2><span class="count-badge">{listedVehicles.length}</span></div>
      {#if searching || !mapReady}<span class="view-hint">{searching ? "Across enabled layers" : "Waiting for map"}</span>{/if}
    </div>
    <div class="vehicle-list">
      {#each listedVehicles.slice(0, 100) as vehicle (vehicle.id)}
        <button class:active={selectedId === vehicle.id} class="vehicle-row" style:--vehicle-color={vehicleColor(vehicle)} aria-pressed={selectedId === vehicle.id} onclick={() => onSelect(vehicle.id)}>
          <span class="row-plane"><Icon name={vehicleIcon(vehicle)} size={20} /></span>
          <span class="vehicle-name"><strong>{vehicle.label}</strong><small>{kindLabel(vehicle)} · {sourceName(vehicle.source)}{isStale(vehicle, now) ? " · stale" : ""}</small></span>
          <span class="vehicle-speed">{vehicle.speedKmh === null ? "—" : Math.round(vehicle.speedKmh)}<small>{vehicle.speedKmh === null ? "unknown" : "km/h"}</small></span>
        </button>
      {:else}
        <div class="empty-state">
          <Icon name="plane" size={25} />
          <p>{loading ? "Looking for vehicles…" : !enabledSources.some((source) => source !== "ttc" || enabledTtcKinds.length > 0) ? "All vehicle types are hidden. Enable a layer or TTC type above." : searching ? "No matching vehicles. Try another route, callsign or identifier." : requestError && vehicleCount === 0 ? "Waiting for a successful update." : vehicleCount === 0 ? "No vehicles received yet. Checking again shortly." : "No vehicles in this view. Pan or zoom out to explore."}</p>
          {#if mapReady && visibleCount > 0}
            <button onclick={onFit}>Find vehicles on map</button>
          {/if}
        </div>
      {/each}
      {#if listedVehicles.length > 100}
        <p class="list-limit">Showing the first 100 of {listedVehicles.length} vehicles. {searching ? "Refine your search to narrow the list." : "Search or zoom in to narrow the list."} All matching vehicles remain on the map.</p>
      {/if}
    </div>
  </section>
  <FeedStatus {requestError} {loading} {lastReceived} {responseAge} {now} {sourceStatuses} {liveConnected} />
</aside>
