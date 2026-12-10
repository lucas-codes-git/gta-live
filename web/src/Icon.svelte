<script>
  import { icons, imageIcons } from "./icons.js";
  let { name, size = 20 } = $props();
</script>

{#if imageIcons[name]}
  <span class="image-icon" style:width={`${size}px`} style:height={`${size}px`} style:mask-image={`url("${imageIcons[name]}")`} style:-webkit-mask-image={`url("${imageIcons[name]}")`} aria-hidden="true"></span>
{:else}
  <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
    <path d={icons[name]}></path>
  </svg>
{/if}
