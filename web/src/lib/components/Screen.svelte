<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon from './Icon.svelte';

  let {
    backHref,
    backLabel,
    children,
  }: { backHref: string; backLabel: string; children: Snippet } = $props();
</script>

<div class="screen">
  <header>
    <!-- The caller resolves the path; the rule only sees the prop. -->
    <!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
    <a class="button button-quiet back" href={backHref}>
      <Icon name="back" size={16} />
      {backLabel}
    </a>
  </header>
  <main>
    {@render children()}
  </main>
</div>

<style>
  .screen {
    display: grid;
    height: 100dvh;
    grid-template-rows: auto 1fr;
  }

  header {
    padding: 22px 16px 10px;
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  main {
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
    .screen {
      max-width: 1180px;
      margin: 0 auto;
      padding: 22px 32px;
      gap: 20px;
    }

    header {
      padding: 0;
    }

    main {
      padding: 0;
      gap: 16px;
      scrollbar-width: auto;
    }
  }
</style>
