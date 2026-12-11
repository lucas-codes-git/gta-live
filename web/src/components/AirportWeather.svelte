<script>
  let { weather, status, error } = $props();
  const airports = ["YYZ", "YTZ"];
  const notice = $derived(error || status?.error || status?.warning || "");
</script>

<details class="airport-weather" class:has-error={!!notice}>
  <summary aria-label={notice ? "Weather report · update issue" : "Weather report"}>Weather{#if notice}<span class="weather-warning" aria-label="Weather update issue">!</span>{/if}</summary>
  <div class="airport-weather-details">
  {#each airports as airport, index}
    {@const item = weather[index]}
    <section class="airport-weather-card" aria-label={`${airport} weather`}>
        <span class="airport-weather-heading"><strong>{airport}</strong><span>{item?.temperature != null ? `${item.temperature} °C` : "—"}</span>{#if notice}<span class="weather-warning" aria-label="Weather update issue">!</span>{/if}</span>
        <span class="airport-weather-condition">{item?.condition || (notice ? "Unavailable" : item ? "Conditions unavailable" : "Waiting for weather")}</span>
        <strong>{item?.station || `${airport} weather`}</strong>
        {#if item}
          <span>{item.windKmh === null ? "Wind unavailable" : `Wind ${item.windKmh} km/h`}</span>
          <small>Observed {new Date(item.observedAt).toLocaleString()}</small>
        {/if}
    </section>
  {/each}
  {#if notice}<p role="status">{notice}{weather.length ? " Last successful data retained." : ""}</p>{/if}
  </div>
</details>
