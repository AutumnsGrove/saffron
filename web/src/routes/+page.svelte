<script lang="ts">
  import { onMount } from 'svelte';
  import { resolve } from '$app/paths';
  import AppFrame from '../lib/components/AppFrame.svelte';
  import Icon from '../lib/components/Icon.svelte';
  import RecipeCard from '../lib/components/RecipeCard.svelte';
  import { listCollections, listRecipes, type Collection, type RecipeSummary } from '../lib/api';
  import { filterRecipes } from '../lib/recipes';

  let recipes = $state<RecipeSummary[] | null>(null);
  let collections = $state<Collection[]>([]);
  let problem = $state('');
  let term = $state('');
  let picked = $state<string | null>(null);

  const shown = $derived(recipes ? filterRecipes(recipes, term, picked) : []);

  async function load() {
    try {
      const [rows, shelves] = await Promise.all([listRecipes(), listCollections()]);
      recipes = rows;
      collections = shelves;
      problem = '';
    } catch {
      recipes = [];
      problem = 'Could not reach the server.';
    }
  }

  onMount(load);
</script>

<AppFrame tab="recipes">
  {#if problem}
    <p class="subtitle" role="status">{problem}</p>
  {:else if recipes === null}
    <p class="subtitle" role="status">Loading.</p>
  {:else if recipes.length === 0}
    <div class="empty">
      <h1 class="title">No recipes yet</h1>
      <p class="empty-line">Paste a link to one you like, or write your own.</p>
      <a class="button button-accent" href={resolve('/write')}>Add a recipe</a>
    </div>
  {:else}
    <div class="head">
      <h1 class="title">Recipes</h1>
      <div class="subtitle">{recipes.length} saved</div>
    </div>

    <label class="search">
      <Icon name="search" size={18} />
      <input
        type="text"
        aria-label="Search your recipes"
        placeholder="Search your recipes"
        bind:value={term}
      />
    </label>

    <div class="chips">
      <button
        type="button"
        class={{ on: picked === null }}
        aria-pressed={picked === null}
        onclick={() => (picked = null)}
      >
        {#if picked === null}<span aria-hidden="true">✓</span>{/if}
        All
      </button>
      {#each collections as c (c.name)}
        <button
          type="button"
          class={{ on: picked === c.name }}
          aria-pressed={picked === c.name}
          onclick={() => (picked = c.name)}
        >
          {#if picked === c.name}<span aria-hidden="true">✓</span>{/if}
          {c.name}
        </button>
      {/each}
    </div>

    {#if shown.length === 0}
      <p class="subtitle">No recipes match “{term.trim()}”.</p>
    {:else}
      <div class="grid">
        {#each shown as recipe (recipe.id)}
          <RecipeCard {recipe} />
        {/each}
      </div>
    {/if}
  {/if}
</AppFrame>

<style>
  .head {
    flex: none;
  }

  .search {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 48px;
    padding: 0 16px;
    border-radius: 999px;
    background: var(--surface);
    color: var(--muted);
    flex: none;
  }

  .search input {
    flex: 1;
    min-width: 0;
    background: transparent;
    border: 0;
    color: var(--text);
    font: 400 15px var(--body);
  }

  .search input::placeholder {
    color: var(--muted);
  }

  .chips {
    display: flex;
    gap: 6px;
    flex: none;
    overflow-x: auto;
    scrollbar-width: none;
  }

  .chips button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    flex: none;
    min-height: 44px;
    padding: 0 14px;
    border: 0;
    border-radius: 999px;
    background: var(--raised);
    color: var(--text);
    font: 600 13.5px var(--body);
    cursor: pointer;
    white-space: nowrap;
  }

  .chips button.on {
    background: var(--accent-soft);
    color: var(--accent);
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
    flex: none;
  }

  .empty {
    padding: 130px 16px 0;
    text-align: center;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 12px;
  }

  .empty-line {
    margin: 0;
    font-size: 14.5px;
    color: var(--muted);
  }

  @media (min-width: 720px) {
    .grid {
      grid-template-columns: repeat(4, minmax(0, 1fr));
      gap: 16px;
    }
  }
</style>
