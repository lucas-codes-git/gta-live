<script>
  import { imageIcons } from "../lib/icons.js";
  let { name, size = 20 } = $props();
</script>

<span class="image-icon" style:width={`${size}px`} style:height={`${size}px`} style:mask-image={`url("${imageIcons[name]}")`} style:-webkit-mask-image={`url("${imageIcons[name]}")`} aria-hidden="true"></span>
