<script>
  import Icon from "../Icon.svelte";
  import { vehicleColor } from "../layers.js";
  import { isInViewport } from "../viewport.js";
  import { kindLabel, vehicleIcon, sourceName, isStale, altitudeLabel, speedLabel, observationLabel } from "../vehicles.js";

  let { vehicle, mapReady, viewport, now, responseAge, isFollowing, followError, onToggleFollow, onClose, onRecenter } = $props();
</script>

<section class="panel details" style:--vehicle-color={vehicleColor(vehicle)} aria-label="Selected vehicle">
  <div class="section-heading">
    <span class="detail-kind"><span class="row-plane"><Icon name={vehicleIcon(vehicle)} size={21} /></span><span>{kindLabel(vehicle)} · {vehicle.source === "adsb" ? "ADS-B" : sourceName(vehicle.source)}</span></span>
    <button class="close-button" aria-label="Close vehicle details" onclick={onClose}><Icon name="close" size={18} /></button>
  </div>
  <h2>{vehicle.label}</h2>
  <p class="detail-subtitle">{vehicle.kind === "plane" ? "ICAO" : "Vehicle"} {vehicle.id.split(":").slice(1).join(":").toUpperCase()}{mapReady && !isInViewport(vehicle, viewport) ? " · Outside current view" : ""}</p>
  <div class="detail-position">
    <Icon name="pin" size={17} />
    <div><span>Position</span><strong>{vehicle.lat.toFixed(4)}, {vehicle.lon.toFixed(4)}</strong></div>
  </div>
  <div class="detail-actions">
    <button class="recenter-button" disabled={!mapReady} title="Return to the latest position at roughly 50 m scale" onclick={() => onRecenter(vehicle.id)}><Icon name="locate" size={14} />Back to vehicle</button>
    <button class="follow-button" class:following={isFollowing} aria-pressed={isFollowing} title={isFollowing ? "Stop following this vehicle" : "Keep the map centered on this vehicle"} onclick={onToggleFollow}>
      <Icon name="locate" size={14} />{isFollowing ? "Stop following" : "Follow"}
    </button>
  </div>
  {#if followError}<p class="follow-warning" role="status">{followError}</p>{/if}
  <dl class="detail-metrics">
    <div><dt><Icon name="speed" size={15} />Ground speed</dt><dd>{speedLabel(vehicle.speedKmh)}</dd></div>
    {#if vehicle.kind === "plane"}
      <div><dt><Icon name="plane" size={15} />Altitude{vehicle.altitudeSource ? ` · ${vehicle.altitudeSource}` : ""}</dt><dd>{altitudeLabel(vehicle)}</dd></div>
    {/if}
    <div><dt><Icon name="locate" size={15} />{vehicle.source === "ttc" || vehicle.source === "miway" ? "Scheduled headsign" : "Destination"}</dt><dd class:muted={!vehicle.destination}>{vehicle.destination || "Unavailable"}</dd></div>
    {#if vehicle.source === "ttc" || vehicle.source === "miway"}
      <div><dt><Icon name="bus" size={15} />Route</dt><dd>{vehicle.routeName || vehicle.routeId || "Unavailable"}</dd></div>
      <div><dt><Icon name="locate" size={15} />Bearing</dt><dd>{vehicle.trackDeg == null ? "Unavailable" : `${Math.round(vehicle.trackDeg)}°`}</dd></div>
    {/if}
  </dl>
  <p class="observation-note">Observed = when the provider recorded this position, not when this map refreshed.</p>
  <div class="detail-footer" class:has-error={isStale(vehicle, now)}><Icon name="clock" size={14} /><span>{observationLabel(vehicle, now)}</span><span>Browser: {responseAge ?? "—"}s ago</span></div>
</section>
