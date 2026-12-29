<script lang="ts">
  import { resolve } from '$app/paths';
  import type { RecipeSummary } from '../api';
  import { formatTime } from '../recipes';
  import Cover from './Cover.svelte';

  let { recipe }: { recipe: RecipeSummary } = $props();
  const time = $derived(formatTime(recipe.minutes));
</script>

<a class="card" href={resolve('/recipes/[id]', { id: String(recipe.id) })}>
  <span class="cover"><Cover name={recipe.name} /></span>
  <span class="text">
    <span class="name">{recipe.name}</span>
    {#if time}<span class="time">{time}</span>{/if}
  </span>
</a>

<style>
  .card {
    display: flex;
    flex-direction: column;
    overflow: hidden;
    border-radius: 16px;
    background: var(--surface);
    color: var(--text);
    text-decoration: none;
  }

  .card:hover {
    color: var(--text);
    background: #241c16;
  }

  .cover {
    display: block;
    height: 104px;
    flex: none;
  }

  .text {
    display: block;
    padding: 10px 12px 12px;
  }

  .name {
    display: block;
    font: 600 15.5px/1.25 var(--head);
    min-height: 39px;
  }

  .time {
    display: block;
    margin-top: 4px;
    font-size: 12px;
    color: var(--muted);
  }
</style>
