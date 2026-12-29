<script lang="ts">
  type IconName = 'whisk' | 'recipes' | 'plan' | 'list' | 'gear' | 'search' | 'back' | 'plus';

  let {
    name,
    size = 20,
    weight = 1.7,
  }: { name: IconName; size?: number; weight?: number } = $props();

  const paths: Record<IconName, string[]> = {
    whisk: ['M14 10l6-6M14 10c2 2 0 6-3 8s-6 3-7 2 0-4 2-7 6-5 8-3zM4 20l10-10'],
    recipes: ['M4 5a2 2 0 0 1 2-2h13v16H6a2 2 0 0 0-2 2zM4 21V5'],
    plan: ['M4 6h16v14H4zM4 10h16M8 3v4M16 3v4'],
    list: ['M3 9h18l-2 11H5zM8 9l3-5M16 9l-3-5'],
    gear: ['M4 7h10M18 7h2M14 5v4M4 17h2M10 17h10M6 15v4'],
    search: ['M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14M20 20l-4-4'],
    back: ['M19 12H5M11 6l-6 6 6 6'],
    plus: ['M12 5v14M5 12h14'],
  };
</script>

<svg
  aria-hidden="true"
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width={weight}
  stroke-linecap="round"
  stroke-linejoin="round"
>
  {#each paths[name] as d (d)}
    <path {d} />
  {/each}
</svg>
