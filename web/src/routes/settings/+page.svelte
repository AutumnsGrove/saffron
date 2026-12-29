<script lang="ts">
  import { onMount } from 'svelte';
  import { version } from '$app/env';
  import { resolve } from '$app/paths';
  import Screen from '../../lib/components/Screen.svelte';
  import { askUpdate, describeUpdate, updateState, type UpdateState } from '../../lib/api';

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

<Screen backHref={resolve('/')} backLabel="Back">
  <h1 class="title">Settings</h1>

  <h2 class="section">Updates</h2>
  <div class="card updates">
    <p class="status" role="status">
      {problem || (updates ? describeUpdate(updates) : 'Loading.')}
    </p>
    <div class="actions">
      <button
        class="button button-soft small"
        type="button"
        onclick={() => ask('check')}
        disabled={!updates?.installed}
      >
        Check
      </button>
      <button
        class="button button-soft small"
        type="button"
        onclick={() => ask('apply')}
        disabled={!updates?.installed || !updates?.available?.update_available}
      >
        Update
      </button>
    </div>
  </div>

  <p class="subtitle build">Build {version}</p>
</Screen>

<style>
  .updates {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 12px;
    padding: 12px 12px 12px 16px;
  }

  .status {
    margin: 0;
    font-size: 14px;
  }

  .actions {
    display: flex;
    gap: 8px;
  }

  .small {
    min-height: 44px;
    padding: 0 20px;
    font-size: 15px;
  }

  .build {
    margin-top: 12px;
  }
</style>
