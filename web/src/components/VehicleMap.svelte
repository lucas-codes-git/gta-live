<script>
  import { onMount, untrack } from "svelte";
  import * as maplibregl from "maplibre-gl";
  import mapWorkerUrl from "maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url";
  import Icon from "../Icon.svelte";
  import { icons, imageIcons } from "../icons.js";
  import { vehicleColor } from "../layers.js";
  import { vehicleFeatures } from "../map-features.js";
  import { kindLabel, vehicleIcon, sourceName, isStale, altitudeLabel, speedLabel, observationLabel } from "../vehicles.js";

  let { vehicles, selectedId, followedId, now, sidebarCollapsed, onSelect, mapReady = $bindable(false), viewport = $bindable(null) } = $props();
  let mapContainer;
  let map;
  let popup;
  const markers = new Map();
  let mapError = $state("");
  let basemapLoaded = $state(false);
  let mapBearing = $state(0);
  let graphicsReady = $state(false);
  let reducedMotion = false;
  const sourceId = "gta-vehicles";
  const planeLayerId = "gta-aircraft";
  const planeWithoutTrackLayerId = "gta-aircraft-no-track";
  const transitLayerId = "gta-transit";
  const selectedLayerId = "gta-selected-vehicle";
  let lastStaleIds = new Set();
  let hoveredId = null;
  let disposed = false;
  let graphicsInitialized = false;
  let mapLoaded = false;

  function staleIds(items, clock) {
    return new Set(items.filter((vehicle) => isStale(vehicle, clock)).map((vehicle) => vehicle.id));
  }

  function setGraphicsData(items, selected, clock) {
    lastStaleIds = staleIds(items, clock);
    if (hoveredId && !items.some((vehicle) => vehicle.id === hoveredId)) {
      hoveredId = null;
      map.getCanvas().style.cursor = "";
      clearPreview();
    }
    map.getSource(sourceId).setData(vehicleFeatures(items, selected, clock));
  }

  async function loadVehicleImages() {
    const { plane, bus, subway, train, locate } = imageIcons;
    const images = { plane, bus, subway, train, locate };
    const loaded = await Promise.all(Object.entries(images).map(([name, url]) => new Promise((resolve, reject) => {
      const image = new Image();
      image.onload = () => resolve([name, image]);
      image.onerror = () => reject(new Error(`Unable to load ${name} vehicle icon.`));
      image.src = url;
    })));
    if (disposed) return;
    const colors = {
      adsb: "--aircraft", ttc: "--ttc", miway: "--miway",
      go: "--go", up: "--up", other: "--teal",
    };
    const styles = getComputedStyle(document.documentElement);
    const canvas = document.createElement("canvas");
    canvas.width = canvas.height = 64;
    const context = canvas.getContext("2d", { willReadFrequently: true });
    if (!context) throw new Error("Unable to prepare vehicle icons.");
    for (const [source, color] of Object.entries(colors)) {
      for (const [name, image] of loaded) {
        context.clearRect(0, 0, 64, 64);
        context.globalCompositeOperation = "source-over";
        context.drawImage(image, 0, 0, 64, 64);
        context.globalCompositeOperation = "source-in";
        context.fillStyle = styles.getPropertyValue(color).trim();
        context.fillRect(0, 0, 64, 64);
        map.addImage(`gta-${source}-${name}`, context.getImageData(0, 0, 64, 64), { pixelRatio: 2 });
      }
    }
  }

  async function initializeGraphics() {
    try {
      await loadVehicleImages();
      if (disposed) return;
      map.addSource(sourceId, { type: "geojson", data: vehicleFeatures([], null, Date.now()) });
      map.addLayer({
        id: selectedLayerId, type: "circle", source: sourceId,
        filter: ["==", ["get", "selected"], true],
        paint: { "circle-radius": 15, "circle-color": "#ffffff", "circle-opacity": 0.6 },
      });
      const layout = {
        "icon-image": ["get", "icon"],
        "icon-allow-overlap": true,
        "icon-ignore-placement": true,
      };
      const paint = { "icon-opacity": ["case", ["get", "stale"], 0.5, 1] };
      map.addLayer({
        id: transitLayerId, type: "symbol", source: sourceId,
        filter: ["==", ["get", "plane"], false],
        layout: { ...layout, "icon-size": 0.5625, "icon-rotation-alignment": "viewport" }, paint,
      });
      map.addLayer({
        id: planeLayerId, type: "symbol", source: sourceId,
        filter: ["all", ["==", ["get", "plane"], true], ["==", ["get", "hasTrack"], true]],
        layout: { ...layout, "icon-size": 0.75, "icon-rotation-alignment": "map", "icon-rotate": ["get", "track"] }, paint,
      });
      map.addLayer({
        id: planeWithoutTrackLayerId, type: "symbol", source: sourceId,
        filter: ["all", ["==", ["get", "plane"], true], ["==", ["get", "hasTrack"], false]],
        layout: { ...layout, "icon-size": 0.75, "icon-rotation-alignment": "viewport" }, paint,
      });
      function featureAt(point) {
        return map.queryRenderedFeatures(point, { layers: [planeWithoutTrackLayerId, planeLayerId, transitLayerId] })[0]?.properties?.id;
      }
      map.on("mousemove", (event) => {
        const id = featureAt(event.point);
        if (id === hoveredId) return;
        hoveredId = id ?? null;
        if (id) {
          map.getCanvas().style.cursor = "pointer";
          previewVehicle(id);
        } else {
          map.getCanvas().style.cursor = "";
          clearPreview();
        }
      });
      map.on("mouseout", () => {
        hoveredId = null;
        map.getCanvas().style.cursor = "";
        clearPreview();
      });
      map.on("click", (event) => {
        const id = featureAt(event.point);
        if (id) onSelect(id);
      });
      graphicsInitialized = true;
      if (mapLoaded) graphicsReady = true;
    } catch (error) {
      if (disposed) return;
      for (const layer of [planeWithoutTrackLayerId, planeLayerId, transitLayerId, selectedLayerId]) {
        if (map.getLayer(layer)) map.removeLayer(layer);
      }
      if (map.getSource(sourceId)) map.removeSource(sourceId);
      mapError = "Optimized vehicle rendering failed. Using standard markers instead.";
      console.error("Vehicle graphics initialization failed", error);
    }
  }

  export function focusVehicle(vehicle) {
    moveToVehicle(vehicle, 16);
  }

  export function followVehicle(vehicle) {
    moveToVehicle(vehicle, null);
  }

  function moveToVehicle(vehicle, zoom) {
    if (!mapReady || !vehicle) return;
    const camera = {
      center: [vehicle.lon, vehicle.lat],
      offset: mapContainer.clientWidth < 720 ? [0, -mapContainer.clientHeight * 0.25] : [0, 0],
      duration: reducedMotion ? 0 : 700,
    };
    if (zoom !== null) camera.zoom = zoom;
    map.easeTo(camera);
  }

  export function clearPreview() {
    popup?.remove();
  }

  export function fitVehicles() {
    if (!mapReady || vehicles.length === 0) return;
    const bounds = new maplibregl.LngLatBounds();
    for (const vehicle of vehicles) bounds.extend([vehicle.lon, vehicle.lat]);
    const compact = mapContainer.clientWidth < 720;
    map.fitBounds(bounds, {
      padding: compact
        ? { top: 65, bottom: Math.min(mapContainer.clientHeight * 0.53, 400), left: 35, right: 35 }
        : { top: 110, bottom: 65, left: sidebarCollapsed ? 65 : 345, right: 65 },
      maxZoom: 12,
      duration: reducedMotion ? 0 : 800,
    });
  }

  function updateViewport() {
    const bounds = map.getBounds();
    viewport = { west: bounds.getWest(), east: bounds.getEast(), south: bounds.getSouth(), north: bounds.getNorth() };
  }

  function updateMarkerAge(marker, vehicle, clock) {
    const stale = isStale(vehicle, clock);
    if (marker.getElement().classList.contains("is-stale") !== stale) {
      marker.getElement().classList.toggle("is-stale", stale);
      marker.setOpacity(stale ? 0.5 : 1);
    }
  }

  function previewVehicle(id) {
    const vehicle = vehicles.find((item) => item.id === id);
    if (!vehicle || !mapReady) return;
    const content = document.createElement("div");
    const title = document.createElement("strong");
    title.textContent = vehicle.label;
    const speed = document.createElement("p");
    speed.textContent = `Ground speed: ${speedLabel(vehicle.speedKmh)}`;
    const destination = document.createElement("p");
    destination.textContent = `Destination: ${vehicle.destination || "unavailable"}`;
    content.append(title, speed, destination);
    if (vehicle.kind === "plane") {
      const altitude = document.createElement("p");
      altitude.textContent = `Altitude: ${altitudeLabel(vehicle)}${vehicle.altitudeSource ? ` (${vehicle.altitudeSource})` : ""}`;
      content.append(altitude);
    }
    const type = document.createElement("p");
    type.textContent = `${sourceName(vehicle.source)} · ${kindLabel(vehicle)}`;
    content.append(type);
    if (vehicle.observedAt) {
      const age = document.createElement("p");
      age.textContent = observationLabel(vehicle, now);
      content.append(age);
    }
    popup.setLngLat([vehicle.lon, vehicle.lat]).setDOMContent(content).addTo(map);
  }

  $effect(() => {
    if (!mapReady) return;
    if (graphicsReady) {
      for (const marker of markers.values()) marker.remove();
      markers.clear();
      setGraphicsData(vehicles, selectedId, untrack(() => now));
      return;
    }
    const visibleIds = new Set(vehicles.map((vehicle) => vehicle.id));
    for (const [id, marker] of markers) {
      if (!visibleIds.has(id)) {
        marker.remove();
        markers.delete(id);
        popup.remove();
      }
    }
    for (const vehicle of vehicles) {
      let marker = markers.get(vehicle.id);
      if (!marker) {
        const button = document.createElement("button");
        button.type = "button";
        button.className = vehicle.kind === "plane" ? "vehicle-marker aircraft-marker" : "vehicle-marker transit-marker";
        button.addEventListener("mouseenter", () => previewVehicle(vehicle.id));
        button.addEventListener("mouseleave", clearPreview);
        button.addEventListener("focus", () => previewVehicle(vehicle.id));
        button.addEventListener("blur", clearPreview);
        button.addEventListener("click", () => onSelect(vehicle.id));
        marker = new maplibregl.Marker({ element: button }).setLngLat([vehicle.lon, vehicle.lat]).addTo(map);
        markers.set(vehicle.id, marker);
      }
      marker.setLngLat([vehicle.lon, vehicle.lat]);
      marker.getElement().setAttribute("aria-label", `View ${kindLabel(vehicle).toLowerCase()} ${vehicle.label}`);
      marker.getElement().setAttribute("aria-pressed", String(vehicle.id === selectedId));
      marker.getElement().classList.toggle("is-selected", vehicle.id === selectedId);
      updateMarkerAge(marker, vehicle, Date.now());
      marker.getElement().style.setProperty("--vehicle-color", vehicleColor(vehicle));
      const iconName = vehicleIcon(vehicle);
      let icon = marker.getElement().firstElementChild;
      if (icon?.dataset.icon !== iconName) {
        if (imageIcons[iconName]) {
          icon = document.createElement("span");
          icon.className = "image-icon";
          icon.style.maskImage = `url("${imageIcons[iconName]}")`;
          icon.style.webkitMaskImage = `url("${imageIcons[iconName]}")`;
        } else {
          icon = document.createElementNS("http://www.w3.org/2000/svg", "svg");
          icon.setAttribute("viewBox", "0 0 24 24");
          const path = document.createElementNS("http://www.w3.org/2000/svg", "path");
          path.setAttribute("d", icons[iconName]);
          icon.append(path);
        }
        icon.dataset.icon = iconName;
        icon.setAttribute("aria-hidden", "true");
        marker.getElement().replaceChildren(icon);
      }
      icon.style.transform =
        `rotate(${vehicle.kind !== "plane" || vehicle.trackDeg == null ? 0 : vehicle.trackDeg - mapBearing}deg)`;
      marker.getElement().classList.toggle("unknown-transit", vehicle.kind === "transit");
    }
  });

  $effect(() => {
    const clock = now;
    if (graphicsReady) {
      const currentStale = staleIds(vehicles, clock);
      if (currentStale.size !== lastStaleIds.size || [...currentStale].some((id) => !lastStaleIds.has(id))) {
        setGraphicsData(vehicles, selectedId, clock);
      }
      return;
    }
    for (const vehicle of vehicles) {
      const marker = markers.get(vehicle.id);
      if (marker) updateMarkerAge(marker, vehicle, clock);
    }
  });

  onMount(() => {
    const motionPreference = matchMedia("(prefers-reduced-motion: reduce)");
    const updateMotion = () => (reducedMotion = motionPreference.matches);
    updateMotion();
    motionPreference.addEventListener("change", updateMotion);
    try {
      maplibregl.setWorkerUrl(mapWorkerUrl);
      map = new maplibregl.Map({
        container: mapContainer,
        style: "https://tiles.openfreemap.org/styles/liberty",
        center: [-79.5, 43.68],
        zoom: 10,
        attributionControl: false,
      });
      map.addControl(new maplibregl.NavigationControl({ showCompass: false }), "top-right");
      map.addControl(new maplibregl.ScaleControl({ unit: "metric" }), "bottom-right");
      map.addControl(new maplibregl.AttributionControl({
        compact: true,
        customAttribution: `Data: <a href="https://adsb.lol/" target="_blank" rel="noopener noreferrer">adsb.lol</a> · <a href="https://open.toronto.ca/dataset/ttc-bustime-real-time-next-vehicle-arrival-nvas/" target="_blank" rel="noopener noreferrer">TTC / Toronto Open Data</a> · <a href="https://www.mississauga.ca/miway-transit/developer-download/" target="_blank" rel="noopener noreferrer">MiWay / City of Mississauga</a> · Icons: <a href="https://phosphoricons.com/" target="_blank" rel="noopener noreferrer">Phosphor (MIT)</a>`,
      }), "bottom-right");
      popup = new maplibregl.Popup({ closeButton: false, closeOnClick: false, focusAfterOpen: false });
      map.once("style.load", initializeGraphics);
      map.once("load", () => {
        mapLoaded = true;
        basemapLoaded = true;
        if (graphicsInitialized) graphicsReady = true;
      });
      map.on("moveend", updateViewport);
      map.on("resize", updateViewport);
      map.on("rotate", () => (mapBearing = map.getBearing()));
      map.on("error", (event) => {
        mapError = event.error?.message || "A map resource could not be loaded.";
        console.error("Map resource failed", event.error);
      });
      updateViewport();
      mapReady = true;
    } catch (error) {
      mapError = `The map could not start: ${error.message}`;
      console.error("Map initialization failed", error);
    }
    return () => {
      disposed = true;
      mapReady = false;
      motionPreference.removeEventListener("change", updateMotion);
      popup?.remove();
      for (const marker of markers.values()) marker.remove();
      markers.clear();
      map?.remove();
    };
  });
</script>

<div class="map" bind:this={mapContainer} role="region" aria-label="Live vehicle map" style:--zoom-in-icon={`url("${imageIcons.zoomIn}")`} style:--zoom-out-icon={`url("${imageIcons.zoomOut}")`}></div>
<div class="map-toolbar">
  <button disabled={!mapReady} aria-label="Center on Pearson" title="Center on Pearson" onclick={() => map.easeTo({ center: [-79.6248, 43.6777], zoom: 11, duration: reducedMotion ? 0 : 700 })}><Icon name="locate" /></button>
  <button disabled={!mapReady || vehicles.length === 0} aria-label="Fit vehicles" title="Fit all filtered vehicles" onclick={fitVehicles}><Icon name="expand" /></button>
</div>
{#if mapError}
  <div class="map-warning" role="alert">
    <strong>Map unavailable or incomplete</strong>
    <span>{mapError} Vehicle details are still available in the list.</span>
  </div>
{:else if !basemapLoaded}
  <div class="map-loading" role="status">Loading basemap… Vehicle positions load independently.</div>
{/if}
<div class="map-key" aria-label="Map legend">
  <span><span class="key-dot"></span> Aircraft</span>
  <span><span class="key-dot ttc-dot"></span> TTC</span>
  <span><span class="key-dot miway-dot"></span> MiWay</span>
  <span><span class="key-dot go-dot"></span> GO <small>Unavailable</small></span>
  <span><span class="key-dot up-dot"></span> UP <small>Unavailable</small></span>
</div>
