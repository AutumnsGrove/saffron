<script lang="ts">
  import type { Snippet } from 'svelte';
  import { resolve } from '$app/paths';
  import Icon from './Icon.svelte';

  type Tab = 'recipes' | 'plan' | 'list';

  let { tab, children }: { tab: Tab; children: Snippet } = $props();

  const tabs: { id: Tab; href: string; label: string }[] = [
    { id: 'recipes', href: resolve('/'), label: 'Recipes' },
    { id: 'plan', href: resolve('/plan'), label: 'Plan' },
    { id: 'list', href: resolve('/list'), label: 'List' },
  ];
</script>

<div class="frame">
  <a class="wordmark" href={resolve('/')} aria-label="Saffron, Recipes">
    <span class="mark" aria-hidden="true"><Icon name="whisk" size={21} weight={1.8} /></span>
    <span class="name">saffron</span>
  </a>

  <div class="actions">
    <a class="add" href={resolve('/write')}>
      <Icon name="plus" size={22} weight={2.2} />
      <span class="sr-only">Add a recipe</span>
    </a>
    <a class="gear" href={resolve('/settings')} aria-label="Settings">
      <Icon name="gear" size={20} />
    </a>
  </div>

  <nav class="tabs" aria-label="Saffron">
    {#each tabs as t (t.id)}
      <a href={t.href} aria-current={t.id === tab ? 'page' : undefined}>
        <span class="glyph" aria-hidden="true"><Icon name={t.id} /></span>
        {t.label}
      </a>
    {/each}
  </nav>

  <main>
    {@render children()}
  </main>
</div>

<style>
  .frame {
    display: grid;
    height: 100dvh;
    grid-template-columns: 1fr auto;
    grid-template-rows: auto 1fr auto;
    grid-template-areas:
      'wordmark gear'
      'main main'
      'tabs tabs';
  }

  .wordmark {
    grid-area: wordmark;
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 22px 16px 10px;
    color: var(--text);
    text-decoration: none;
  }

  .mark {
    width: 32px;
    height: 32px;
    border-radius: 10px;
    background: var(--raised);
    color: var(--accent);
    display: flex;
    align-items: center;
    justify-content: center;
    flex: none;
  }

  .name {
    font: 600 27px var(--head);
    letter-spacing: -0.6px;
  }

  .actions {
    grid-area: gear;
    align-self: start;
    display: flex;
    gap: 8px;
    margin: 22px 16px 10px 0;
  }

  .add,
  .gear {
    width: 44px;
    height: 44px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    flex: none;
    text-decoration: none;
    position: relative;
  }

  .add {
    background: var(--accent);
    color: var(--ink);
  }

  .add:hover {
    background: var(--accent-hover);
    color: var(--ink);
  }

  .gear {
    background: var(--surface);
    color: var(--muted);
  }

  .gear:hover {
    color: var(--text);
  }

  .tabs {
    grid-area: tabs;
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    padding: 8px 8px 14px;
    border-top: 1px solid var(--line);
    background: var(--bg);
  }

  .tabs a {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 2px;
    min-height: 52px;
    color: var(--muted);
    text-decoration: none;
    font: 600 11.5px var(--body);
  }

  .tabs a:hover {
    color: var(--text);
  }

  .tabs a[aria-current='page'] {
    color: var(--accent);
  }

  .glyph {
    width: 56px;
    height: 30px;
    border-radius: 99px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .tabs a[aria-current='page'] .glyph {
    background: var(--accent-soft);
  }

  main {
    grid-area: main;
    min-width: 0;
    min-height: 0;
    overflow-y: auto;
    padding: 4px 16px 12px;
    display: flex;
    flex-direction: column;
    gap: 12px;
    scrollbar-width: none;
  }

  @media (min-width: 720px) {
    .frame {
      max-width: 1180px;
      margin: 0 auto;
      padding: 22px 32px;
      grid-template-columns: auto 1fr auto;
      grid-template-rows: auto 1fr;
      grid-template-areas:
        'wordmark tabs gear'
        'main main main';
      column-gap: 20px;
      row-gap: 20px;
    }

    .wordmark {
      padding: 0;
      align-self: center;
    }

    .actions {
      margin: 0;
      align-self: center;
      gap: 10px;
    }

    .add {
      width: auto;
      height: 44px;
      padding: 0 20px;
      border-radius: 999px;
      gap: 8px;
      font: 600 15px var(--body);
      white-space: nowrap;
    }

    /* On a computer the words are on the button itself. */
    .add .sr-only {
      position: static;
      width: auto;
      height: auto;
      margin: 0;
      overflow: visible;
      clip-path: none;
    }

    .tabs {
      display: flex;
      gap: 4px;
      padding: 0;
      border-top: 0;
      background: transparent;
      align-self: center;
    }

    .tabs a {
      flex: none;
      flex-direction: row;
      gap: 8px;
      min-height: 44px;
      padding: 0 20px;
      border-radius: 999px;
      font: 600 15px var(--body);
    }

    .glyph {
      width: auto;
      height: auto;
    }

    main {
      padding: 0;
      gap: 16px;
      scrollbar-width: auto;
    }
  }
</style>
