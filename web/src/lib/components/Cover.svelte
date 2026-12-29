<script lang="ts">
  import { coverFor } from '../cover';

  let { name }: { name: string } = $props();
  const cover = $derived(coverFor(name));
</script>

<svg aria-hidden="true" viewBox="0 0 200 120" preserveAspectRatio="xMidYMid slice">
  <rect width="200" height="120" fill={cover.bg} />
  <circle cx="100" cy="62" r="50" fill="#efe4d6" />
  <circle cx="100" cy="62" r="39" fill={cover.food} />
  <g fill={cover.bit}>
    <circle cx="84" cy="50" r="9" />
    <circle cx="114" cy="68" r="11" />
    <circle cx="92" cy="80" r="6" />
    <circle cx="116" cy="44" r="5" />
  </g>
  <g fill="#6f9a55">
    <ellipse cx="103" cy="57" rx="9" ry="4" transform="rotate(-35 103 57)" />
    <ellipse cx="78" cy="68" rx="8" ry="3.5" transform="rotate(30 78 68)" />
  </g>
</svg>

<style>
  svg {
    display: block;
    width: 100%;
    height: 100%;
  }
</style>
