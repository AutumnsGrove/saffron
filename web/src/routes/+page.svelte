<script lang="ts">
  import { onMount } from 'svelte';
  import { version } from '$app/env';
  import { askUpdate, describeUpdate, updateState, type UpdateState } from '../lib/api';

  let updates = $state<UpdateState>();
  let problem = $state('');

  async function load() {
    try {
      updates = await updateState();
      problem = '';
    } catch {
      problem = 'Could not reach the server.';
    }
  }

  async function ask(what: 'check' | 'apply') {
    try {
      await askUpdate(what);
      await load();
    } catch {
      problem = 'Could not send the request.';
    }
  }

  onMount(load);
</script>

<main>
  <h1>Saffron</h1>
  <p>Your recipes, shopping list and meal plan in one place.</p>
  <p>Nothing to do here yet.</p>

  <section aria-labelledby="updates">
    <h2 id="updates">Updates</h2>
    <p role="status">{problem || (updates ? describeUpdate(updates) : 'Loading.')}</p>
    <button type="button" onclick={() => ask('check')} disabled={!updates?.installed}>Check</button>
    <button
      type="button"
      onclick={() => ask('apply')}
      disabled={!updates?.installed || !updates.available?.update_available}
    >
      Update
    </button>
    <p><small>Build {version}</small></p>
  </section>
</main>

<style>
  :global(body) {
    margin: 0;
    background: #101014;
    color: #f2f2f5;
    font-family: system-ui, sans-serif;
  }
  main {
    max-width: 36rem;
    margin: 0 auto;
    padding: 2rem 1rem;
  }
  h1 {
    font-weight: 300;
    font-size: 2.5rem;
    border-bottom: 4px solid #e0762b;
  }
  button {
    min-height: 44px;
    min-width: 6rem;
    margin-right: 0.5rem;
    font: inherit;
  }
  button:focus-visible {
    outline: 3px solid #e0762b;
    outline-offset: 2px;
  }
</style>
