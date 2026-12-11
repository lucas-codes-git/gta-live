<script>
  import Icon from "./Icon.svelte";
  import { layers, ttcTypes } from "../lib/layers.js";

  let { enabledSources, enabledTtcKinds, mapReady, inViewCount, onToggleLayer, onToggleTtcKind } = $props();
</script>

<section class="layers" aria-label="Transit types">
  <div class="section-caption"><h2>Transit types</h2><span>{enabledSources.length} enabled</span></div>
  {#each layers as layer (layer.source)}
    <label class="layer-row" class:disconnected={!layer.connected} style:--layer-color={layer.color}>
      <span class="layer-icon"><Icon name={layer.icon} size={16} /></span>
      <span class="layer-name">{layer.name}</span>
      {#if layer.connected}
        <span class="layer-count" title="Vehicles in map bounds, before visibility and search filters">{mapReady ? inViewCount(layer.source) : "—"}</span>
      {:else}
        <span class="not-connected" title="Metrolinx API access is pending. No live data is connected.">Unavailable</span>
      {/if}
      <input type="checkbox" role="switch" aria-label={`Show ${layer.name} layer`} checked={enabledSources.includes(layer.source)} disabled={!layer.connected} onchange={(event) => onToggleLayer(layer.source, event.currentTarget.checked)} />
      <span class="switch-track" aria-hidden="true"></span>
    </label>
    {#if layer.source === "ttc"}
      <fieldset class="ttc-types">
        <legend class="sr-only">TTC vehicle types</legend>
        {#each ttcTypes as type (type.kind)}
          <label class="layer-row ttc-type-row" class:disconnected={!type.connected}>
            <span class="ttc-type-icon"><Icon name={type.icon} size={15} /></span>
            <span class="layer-name">{type.name}</span>
            {#if type.connected}
              <span class="layer-count" title="Vehicles of this scheduled type in map bounds, before visibility and search filters">{mapReady ? inViewCount("ttc", type.kind) : "—"}</span>
            {:else}
              <span class="type-unavailable">Live positions unavailable</span>
            {/if}
            <input type="checkbox" role="switch" aria-label={`Show TTC ${type.name}`} checked={type.connected && enabledTtcKinds.includes(type.kind)} disabled={!type.connected || !enabledSources.includes("ttc")} onchange={(event) => onToggleTtcKind(type.kind, event.currentTarget.checked)} />
            <span class="switch-track" aria-hidden="true"></span>
          </label>
        {/each}
      </fieldset>
    {/if}
  {/each}
</section>
