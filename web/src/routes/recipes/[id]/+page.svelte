<script lang="ts">
  import { resolve } from '$app/paths';
  import { page } from '$app/state';
  import Screen from '../../../lib/components/Screen.svelte';
  import Cover from '../../../lib/components/Cover.svelte';
  import { getRecipe, type Recipe } from '../../../lib/api';
  import { ingredientParts, metaLine } from '../../../lib/recipes';

  let recipe = $state<Recipe | null>(null);
  let problem = $state('');
  let part = $state<'ingredients' | 'method'>('ingredients');

  const meta = $derived(recipe ? metaLine(recipe) : '');
  const rows = $derived(recipe ? recipe.ingredients.map(ingredientParts) : []);

  $effect(() => {
    const wanted = Number(page.params.id);
    recipe = null;
    problem = '';
    if (!Number.isInteger(wanted) || wanted <= 0) {
      problem = 'No such recipe.';
      return;
    }
    let live = true;
    getRecipe(wanted)
      .then((r) => {
        if (live) recipe = r;
      })
      .catch((err: unknown) => {
        if (!live) return;
        problem =
          err instanceof Error && err.message === 'no such recipe'
            ? 'No such recipe.'
            : 'Could not reach the server.';
      });
    return () => {
      live = false;
    };
  });
</script>

<Screen backHref={resolve('/')} backLabel="Recipes">
  {#if problem}
    <p class="subtitle" role="status">{problem}</p>
  {:else if recipe === null}
    <p class="subtitle" role="status">Loading.</p>
  {:else}
    <div class="body" data-part={part}>
      <div class="left">
        <div class="cover"><Cover name={recipe.name} /></div>

        <div class="heading">
          <h1 class="title">{recipe.name}</h1>
          <div class="subtitle">{meta}</div>
        </div>

        <h2 class="section method-title">Method</h2>

        <section class="method card" aria-label="Method">
          {#if recipe.steps.length === 0}
            <p class="none">No method steps.</p>
          {:else}
            {#each recipe.steps as step, i (i)}
              <div class="step">
                <strong class="no">{i + 1}</strong>
                <span>{step.text}</span>
              </div>
            {/each}
          {/if}
        </section>
      </div>

      <div class="right">
        <div class="serves card">
          <span class="label">Serves</span>
          <strong class="count">{recipe.serves}</strong>
        </div>

        <div class="seg" role="group" aria-label="Recipe parts">
          <button
            type="button"
            aria-pressed={part === 'ingredients'}
            onclick={() => (part = 'ingredients')}
          >
            Ingredients
          </button>
          <button type="button" aria-pressed={part === 'method'} onclick={() => (part = 'method')}>
            Method
          </button>
        </div>

        <section class="ingredients card" aria-label="Ingredients">
          {#if rows.length === 0}
            <p class="none">No ingredients listed.</p>
          {:else}
            {#each rows as parts, i (i)}
              <div class="ingredient">
                <span class="food">{parts.name}</span>
                {#if parts.amount}<strong class="amount">{parts.amount}</strong>{/if}
              </div>
            {/each}
          {/if}
        </section>
      </div>
    </div>
  {/if}
</Screen>

<style>
  .body {
    display: grid;
    gap: 10px;
    grid-template-columns: minmax(0, 1fr);
  }

  /* On a phone the two columns dissolve, so the pieces stack in reading order. */
  .left,
  .right {
    display: contents;
  }

  .cover {
    order: 1;
    height: 150px;
    border-radius: 18px;
    overflow: hidden;
  }

  .heading {
    order: 2;
  }

  .serves {
    order: 3;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 10px 16px;
  }

  .label {
    font-size: 14px;
    color: var(--muted);
  }

  .count {
    font: 600 20px var(--head);
  }

  .seg {
    order: 4;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 4px;
    padding: 4px;
    border-radius: 999px;
    background: var(--surface);
  }

  .seg button {
    min-height: 44px;
    border: 0;
    border-radius: 999px;
    background: transparent;
    color: var(--muted);
    font: 600 15px var(--body);
    cursor: pointer;
  }

  .seg button[aria-pressed='true'] {
    background: var(--edge);
    color: var(--text);
  }

  .method-title {
    order: 6;
    display: none;
  }

  .ingredients {
    order: 5;
    padding: 4px 16px;
  }

  .method {
    order: 6;
    padding: 6px 16px;
  }

  .body[data-part='ingredients'] .method {
    display: none;
  }

  .body[data-part='method'] .ingredients {
    display: none;
  }

  .ingredient {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 8px 0;
    border-bottom: 1px solid var(--line);
    font-size: 14.5px;
  }

  .ingredient:last-child {
    border-bottom: 0;
  }

  .food {
    flex: 1;
  }

  .amount {
    color: var(--accent);
    font-weight: 600;
  }

  .step {
    display: flex;
    gap: 14px;
    padding: 10px 0;
    font-size: 14.5px;
  }

  .no {
    width: 18px;
    flex: none;
    font-family: var(--head);
    color: var(--accent);
  }

  .none {
    margin: 0;
    padding: 10px 0;
    font-size: 14px;
    color: var(--muted);
  }

  @media (min-width: 900px) {
    .body {
      grid-template-columns: minmax(0, 1fr) 360px;
      align-items: start;
      gap: 28px;
    }

    .left,
    .right {
      display: flex;
      flex-direction: column;
      gap: 10px;
      min-width: 0;
    }

    .cover {
      height: 190px;
    }

    .seg {
      display: none;
    }

    .method-title {
      display: block;
      margin: 8px 0 0;
    }

    .body[data-part] .method,
    .body[data-part] .ingredients {
      display: block;
    }
  }
</style>
