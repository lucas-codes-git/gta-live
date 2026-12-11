<script>
  import { nextCheckLabel, sourceName } from "../lib/vehicles.js";

  let { requestError, loading, responseAge, now, sourceStatuses, liveConnected } = $props();

  function lastFetchLabel(status) {
    if (!status.lastSuccess) return status.error ? "No successful update" : "Waiting for data";
    return `Fetched ${Math.max(0, Math.floor((now - Date.parse(status.lastSuccess)) / 1000))}s ago`;
  }
</script>

<div class="feed-status" class:has-error={requestError}>
  <span>{requestError ? "Browser refresh failed" : loading ? "Waiting for the first update" : `Browser refreshed ${responseAge}s ago`}</span>
  <span class="refresh-countdown" title={liveConnected ? "New positions trigger a map check immediately." : "Live connection reconnecting; periodic map checks continue."}>{liveConnected ? "Live updates" : "Reconnecting"}</span>
</div>
<div class="source-status-list" aria-label="Vehicle source status">
  {#each sourceStatuses as status (status.source)}
    {@const connected = !!status.lastSuccess && !status.error}
    <div class="source-status">
      <span
        class="status-dot"
        class:offline={!connected}
        role="img"
        aria-label={`${sourceName(status.source)} ${connected ? "connected" : "disconnected"}`}
        title={`${sourceName(status.source)} ${connected ? "connected" : "disconnected"}`}
      ></span>
      <strong>{sourceName(status.source)}</strong>
      <span class="source-timing"><small>{lastFetchLabel(status)}</small><small class="refresh-countdown">{nextCheckLabel(status.nextFetch, now)}</small></span>
    </div>
  {/each}
</div>
