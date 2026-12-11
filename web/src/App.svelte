<script>
  import { onMount, tick } from "svelte";
  import Icon from "./components/Icon.svelte";
  import brandMark from "./images/gta-live-mark.svg?raw";
  import VehicleMap from "./components/VehicleMap.svelte";
  import VehicleSidebar from "./components/VehicleSidebar.svelte";
  import VehicleDetails from "./components/VehicleDetails.svelte";
  import AirportWeather from "./components/AirportWeather.svelte";
  import { ttcTypes } from "./lib/layers.js";
  import { isInViewport } from "./lib/viewport.js";
  import { validVehicle, matchesTtcKind } from "./lib/vehicles.js";

  let vehicles = $state([]);
  let stations = $state([]);
  let bikesEnabled = $state(false);
  let weather = $state([]);
  let weatherStatus = $state(null);
  let weatherError = $state("");
  let sourceStatuses = $state([]);
  let query = $state("");
  let selectedId = $state(null);
  let followedId = $state(null);
  let followError = $state("");
  let loading = $state(true);
  let requestError = $state("");
  let mapReady = $state(false);
  let lastReceived = $state(null);
  let liveConnected = $state(false);
  let now = $state(Date.now());
  let viewport = $state(null);
  let enabledSources = $state(["adsb", "ttc", "miway"]);
  let enabledTtcKinds = $state(["bus", "streetcar", "transit"]);
  let sidebarCollapsed = $state(false);
  let detailsMinimized = $state(false);
  let mapView;
  let sidebar;

  const FOLLOW_STORAGE_KEY = "gta-live.followed-vehicle";

  const visibleVehicles = $derived(
    vehicles.filter((vehicle) =>
      enabledSources.includes(vehicle.source) &&
      (vehicle.source !== "ttc" || enabledTtcKinds.some((kind) => matchesTtcKind(vehicle, kind))) &&
      `${vehicle.label} ${vehicle.id} ${vehicle.routeName ?? ""} ${vehicle.destination ?? ""} ${vehicle.kind} ${vehicle.source}`.toLowerCase().includes(query.trim().toLowerCase()),
    ).sort((a, b) => a.id.localeCompare(b.id)),
  );
  const searching = $derived(query.trim().length > 0);
  const listedVehicles = $derived(searching || !mapReady ? visibleVehicles : visibleVehicles.filter((vehicle) => isInViewport(vehicle, viewport)));
  const selected = $derived(vehicles.find((vehicle) => vehicle.id === selectedId));
  const responseAge = $derived(lastReceived === null ? null : Math.max(0, Math.floor((now - lastReceived) / 1000)));

  function selectVehicle(id) {
    if (followedId && followedId !== id) setFollowedVehicle(null);
    detailsMinimized = false;
    selectedId = id;
    mapView?.focusVehicle(vehicles.find((vehicle) => vehicle.id === id));
  }

  function setFollowedVehicle(id) {
    followedId = id;
    followError = "";
    try {
      if (id) localStorage.setItem(FOLLOW_STORAGE_KEY, id);
      else localStorage.removeItem(FOLLOW_STORAGE_KEY);
    } catch (error) {
      followError = "Follow preference could not be saved; it may not survive a browser refresh.";
      console.error("Saving followed vehicle failed", error);
    }
  }

  function toggleFollow() {
    if (selected) setFollowedVehicle(followedId === selected.id ? null : selected.id);
  }

  function clearSelection() {
    selectedId = null;
    detailsMinimized = false;
    if (followedId) setFollowedVehicle(null);
    mapView?.clearPreview();
  }

  function selectStation(station) {
    clearSelection();
    mapView?.focusStation(station);
  }

  function updateWeather(data, status, error) {
    if (data !== null) weather = data;
    if (status !== null) weatherStatus = status;
    weatherError = error;
  }

  function toggleLayer(source, enabled) {
    enabledSources = enabled ? [...enabledSources, source] : enabledSources.filter((item) => item !== source);
    if (source === "ttc") {
      enabledTtcKinds = enabled ? ttcTypes.filter((type) => type.connected).map((type) => type.kind) : [];
    }
  }

  function toggleTtcKind(kind, enabled) {
    enabledTtcKinds = enabled ? [...enabledTtcKinds, kind] : enabledTtcKinds.filter((item) => item !== kind);
  }

  function inViewCount(source, kind) {
    return vehicles.filter((vehicle) =>
      vehicle.source === source && (!kind || matchesTtcKind(vehicle, kind)) && isInViewport(vehicle, viewport),
    ).length;
  }

  $effect(() => {
    if (selectedId && !visibleVehicles.some((vehicle) => vehicle.id === selectedId)) clearSelection();
  });

  let lastFollowedId = null;
  let lastFollowedPosition = null;
  $effect(() => {
    if (!followedId) {
      lastFollowedId = null;
      lastFollowedPosition = null;
      return;
    }
    if (!mapReady) return;
    const vehicle = vehicles.find((item) => item.id === followedId);
    if (!vehicle) {
      lastFollowedId = null;
      lastFollowedPosition = null;
      return;
    }
    const position = `${vehicle.lat}:${vehicle.lon}`;
    if (lastFollowedId !== followedId) mapView?.focusVehicle(vehicle);
    else if (lastFollowedPosition !== position) mapView?.followVehicle(vehicle);
    lastFollowedId = followedId;
    lastFollowedPosition = position;
  });

  onMount(() => {
    let destroyed = false;
    let nextRefresh;
    let activeRequest;
    let pendingRefresh = false;
    let socket;
    let reconnectTimer;
    let reconnectDelay = 1000;

    try {
      followedId = localStorage.getItem(FOLLOW_STORAGE_KEY);
    } catch (error) {
      followError = "Follow preference could not be loaded from browser storage.";
      console.error("Loading followed vehicle failed", error);
    }

    async function refresh() {
      if (destroyed) return;
      if (activeRequest) {
        pendingRefresh = true;
        return;
      }
      clearTimeout(nextRefresh);
      const controller = new AbortController();
      activeRequest = controller;
      const timeout = setTimeout(() => controller.abort(), 10000);
      try {
        const [response, statusResponse] = await Promise.all(
          ["/api/vehicles", "/api/sources"].map((url) => fetch(url, { signal: controller.signal, cache: "no-store" })),
        );
        if (!response.ok) throw new Error(`Vehicle request failed (HTTP ${response.status}).`);
        if (!statusResponse.ok) throw new Error(`Source status request failed (HTTP ${statusResponse.status}).`);
        const [data, statuses] = await Promise.all([response.json(), statusResponse.json()]);
        if (!Array.isArray(data) || !data.every(validVehicle) || new Set(data.map((vehicle) => vehicle.id)).size !== data.length) {
          throw new Error("The vehicle API returned an unexpected data format.");
        }
        if (!Array.isArray(statuses) || !statuses.every((status) =>
          status && typeof status.source === "string" &&
          (status.lastSuccess === null || (typeof status.lastSuccess === "string" && Number.isFinite(Date.parse(status.lastSuccess)))) &&
          (status.nextFetch == null || (typeof status.nextFetch === "string" && Number.isFinite(Date.parse(status.nextFetch)))) &&
          (status.error == null || typeof status.error === "string") &&
          (status.warning == null || typeof status.warning === "string"))) {
          throw new Error("The source status API returned an unexpected data format.");
        }
        if (destroyed) return;
        vehicles = data;
        sourceStatuses = statuses;
        if (followedId && !data.some((vehicle) => vehicle.id === followedId)) setFollowedVehicle(null);
        if (followedId) selectedId = followedId;
        else if (selectedId && !data.some((vehicle) => vehicle.id === selectedId)) selectedId = null;
        lastReceived = Date.now();
        requestError = "";
      } catch (error) {
        if (destroyed) return;
        requestError = controller.signal.aborted
          ? "The vehicle request timed out. Retrying automatically."
          : `${error.message} Retrying automatically.`;
        console.error("Vehicle refresh failed", error);
      } finally {
        clearTimeout(timeout);
        activeRequest = null;
        if (!destroyed) {
          loading = false;
          now = Date.now();
          const delay = pendingRefresh ? 0 : 5000;
          pendingRefresh = false;
          nextRefresh = setTimeout(refresh, delay);
        }
      }
    }

    function scheduleReconnect() {
      liveConnected = false;
      if (destroyed) return;
      reconnectTimer = setTimeout(connectLive, reconnectDelay);
      reconnectDelay = Math.min(reconnectDelay * 2, 30000);
    }

    function connectLive() {
      if (destroyed) return;
      const protocol = location.protocol === "https:" ? "wss:" : "ws:";
      try {
        socket = new WebSocket(`${protocol}//${location.host}/api/live`);
      } catch (error) {
        console.error("Live connection could not start; polling remains active.", error);
        scheduleReconnect();
        return;
      }
      socket.onopen = () => {
        liveConnected = true;
        reconnectDelay = 1000;
      };
      socket.onmessage = (event) => {
        if (event.data === "update") refresh();
        else console.error("Unexpected live update message", event.data);
      };
      socket.onerror = () => console.error("Live connection failed; polling remains active.");
      socket.onclose = scheduleReconnect;
    }

    refresh();
    connectLive();
    const clock = setInterval(() => (now = Date.now()), 1000);
    return () => {
      destroyed = true;
      activeRequest?.abort();
      clearTimeout(nextRefresh);
      clearTimeout(reconnectTimer);
      socket?.close();
      clearInterval(clock);
    };
  });
</script>

<svelte:window onkeydown={async (event) => {
  if (event.key === "Escape") clearSelection();
  if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
    event.preventDefault();
    sidebarCollapsed = false;
    clearSelection();
    await tick();
    sidebar?.focusSearch();
  }
}} />

<div class="app-shell" class:sidebar-collapsed={sidebarCollapsed} class:has-selection={!!selected}>
  <header class="topbar">
    <a class="brand" href="/gta-live" aria-label="GTA Live home">
      <span class="brand-symbol" aria-hidden="true">{@html brandMark}</span>
      <h1>GTA <span class="brand-light">Live</span></h1>
    </a>
    <AirportWeather {weather} status={weatherStatus} error={weatherError} />
  </header>
  <main>
    <VehicleMap bind:this={mapView} vehicles={visibleVehicles} {selectedId} {stations} {bikesEnabled} {now} {sidebarCollapsed} onSelect={selectVehicle} onStationSelect={selectStation} onAirportSelect={() => { if (followedId) setFollowedVehicle(null); }} bind:mapReady bind:viewport />
    <button class="sidebar-toggle" aria-label={sidebarCollapsed ? "Show layers and aircraft list" : "Hide layers and aircraft list"} aria-expanded={!sidebarCollapsed} aria-controls="aircraft-sidebar" onclick={() => (sidebarCollapsed = !sidebarCollapsed)}>
      <span class:flipped={sidebarCollapsed}><Icon name="chevron" size={17} /></span>
    </button>
    <VehicleSidebar
      bind:this={sidebar} bind:query collapsed={sidebarCollapsed} {searching} {listedVehicles} {selectedId} {mapReady}
      {enabledSources} {enabledTtcKinds} {loading} {requestError} {sourceStatuses} {now} {lastReceived} {responseAge} {liveConnected}
      {viewport} {bikesEnabled} onToggleBikes={(enabled) => (bikesEnabled = enabled)} onStations={(data) => (stations = data)} onStationSelect={selectStation}
      onWeather={updateWeather}
      vehicleCount={vehicles.length} visibleCount={visibleVehicles.length} {inViewCount}
      onToggleLayer={toggleLayer} onToggleTtcKind={toggleTtcKind} onSelect={selectVehicle} onFit={() => mapView?.fitVehicles()}
    />
    {#if selected}
      <VehicleDetails
        vehicle={selected} {mapReady} {viewport} {now} {responseAge} {followError}
        minimized={detailsMinimized} onToggleMinimize={() => (detailsMinimized = !detailsMinimized)}
        isFollowing={followedId === selected.id} onToggleFollow={toggleFollow}
        onClose={clearSelection} onRecenter={selectVehicle}
      />
    {/if}
  </main>
</div>
