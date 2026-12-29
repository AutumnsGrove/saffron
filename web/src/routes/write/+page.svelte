<script lang="ts">
  import { goto } from '$app/navigation';
  import { resolve } from '$app/paths';
  import Screen from '../../lib/components/Screen.svelte';
  import Icon from '../../lib/components/Icon.svelte';
  import { createRecipe } from '../../lib/api';

  let name = $state('');
  let serves = $state('4');
  let minutes = $state('');
  let steps = $state<{ text: string }[]>([{ text: '' }]);
  let problem = $state('');
  let saving = $state(false);

  function addStep() {
    steps.push({ text: '' });
  }

  async function save(event: SubmitEvent) {
    event.preventDefault();
    if (saving) return;
    problem = '';

    const title = name.trim();
    if (title === '') {
      problem = 'Add a name for the recipe.';
      return;
    }
    const servesCount = Number(serves.trim() === '' ? 4 : serves.trim());
    if (!Number.isInteger(servesCount) || servesCount < 1 || servesCount > 99) {
      problem = 'Serves is a whole number from 1 to 99.';
      return;
    }
    const timeText = minutes.trim();
    const minutesCount = timeText === '' ? 0 : Number(timeText);
    if (!Number.isInteger(minutesCount) || minutesCount < 0 || minutesCount > 1440) {
      problem = 'Time is a number of minutes.';
      return;
    }

    saving = true;
    try {
      const saved = await createRecipe({
        name: title,
        serves: servesCount,
        minutes: minutesCount,
        steps: steps.map((step) => ({ text: step.text.trim() })).filter((step) => step.text !== ''),
      });
      await goto(resolve('/recipes/[id]', { id: String(saved.id) }));
    } catch (err) {
      problem = err instanceof Error ? err.message : 'Could not send the recipe.';
      saving = false;
    }
  }
</script>

<Screen backHref={resolve('/')} backLabel="Cancel">
  <div class="head">
    <h1 class="title">Write a recipe</h1>
    <div class="subtitle">Only the name is needed.</div>
  </div>

  <form id="write" onsubmit={save}>
    <label class="field">
      <span class="section">Name</span>
      <input type="text" bind:value={name} autocomplete="off" />
    </label>

    <div class="pair">
      <label class="field">
        <span class="section">Serves</span>
        <input type="text" inputmode="numeric" bind:value={serves} />
      </label>
      <label class="field">
        <span class="section">Time</span>
        <input type="text" inputmode="numeric" placeholder="Minutes" bind:value={minutes} />
      </label>
    </div>

    <h2 class="section">Method</h2>
    {#each steps as step, i (i)}
      <label class="field">
        <span class="section">Step {i + 1}</span>
        <textarea rows="2" bind:value={step.text}></textarea>
      </label>
    {/each}
    <button class="button button-quiet add-step" type="button" onclick={addStep}>
      <Icon name="plus" size={16} />
      Add a step
    </button>

    {#if problem}
      <p class="problem" role="alert">{problem}</p>
    {/if}
  </form>

  {#snippet footer()}
    <button class="button button-accent save" type="submit" form="write" disabled={saving}>
      Save recipe
    </button>
  {/snippet}
</Screen>

<style>
  .head {
    flex: none;
  }

  form {
    display: flex;
    flex-direction: column;
    gap: 10px;
    min-width: 0;
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: 6px;
    flex: none;
  }

  .field input {
    width: 100%;
    height: 48px;
    padding: 0 18px;
    border: 1px solid var(--line);
    border-radius: 999px;
    background: var(--surface);
    color: var(--text);
    font: 400 15px var(--body);
  }

  .field textarea {
    width: 100%;
    resize: none;
    padding: 12px 16px;
    border: 1px solid var(--line);
    border-radius: 16px;
    background: var(--surface);
    color: var(--text);
    font: 400 14.5px/1.6 var(--body);
  }

  .field input::placeholder,
  .field textarea::placeholder {
    color: var(--muted);
  }

  .pair {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
  }

  .add-step {
    align-self: flex-start;
    gap: 8px;
  }

  .problem {
    margin: 0;
    font-size: 14px;
    color: #f29486;
  }

  .save {
    flex: 1;
  }

  @media (min-width: 720px) {
    form {
      max-width: 560px;
    }

    .save {
      flex: none;
      min-width: 180px;
    }
  }
</style>
