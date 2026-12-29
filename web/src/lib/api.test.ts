import { describe, expect, it } from 'vitest';
import {
  askUpdate,
  createRecipe,
  describeUpdate,
  getRecipe,
  listCollections,
  listRecipes,
  updateState,
} from './api';

const answer = (status: number, body = '{}') =>
  (async () => new Response(body, { status })) as typeof fetch;

describe('updates', () => {
  const on = { installed: true, pending: false };
  it('says what the watcher said', () => {
    expect(describeUpdate({ installed: false, pending: false })).toBe(
      'The updater is not installed.',
    );
    expect(describeUpdate({ ...on, pending: true })).toBe('An update is waiting to run.');
    expect(describeUpdate({ ...on, result: { status: 'failed', detail: 'no disk' } })).toBe(
      'The last update failed: no disk',
    );
    expect(describeUpdate({ ...on, available: { update_available: true, latest: 'b' } })).toBe(
      'A new version is available.',
    );
    expect(describeUpdate(on)).toBe('Not checked yet.');
  });

  it('reads the state and reports a refusal', async () => {
    await expect(updateState(answer(200, '{"installed":true}'))).resolves.toEqual({
      installed: true,
    });
    await expect(updateState(answer(500))).rejects.toThrow('500');
    await expect(askUpdate('check', answer(202, ''))).resolves.toBeUndefined();
    await expect(askUpdate('apply', answer(403))).rejects.toThrow('403');
  });
});

describe('the recipe box', () => {
  it('asks for what it needs', async () => {
    const asked: string[] = [];
    const spy = (async (url: string) => {
      asked.push(url);
      return new Response('[]', { status: 200 });
    }) as unknown as typeof fetch;
    await listRecipes(null, spy);
    await listRecipes('Week nights', spy);
    await listCollections(spy);
    await expect(getRecipe(7, answer(200, '{"id":7,"name":"Toast"}'))).resolves.toMatchObject({
      id: 7,
    });
    expect(asked).toEqual([
      '/api/recipes',
      '/api/recipes?collection=Week%20nights',
      '/api/collections',
    ]);
  });

  it('shows the words the server refused with, and the status when there are none', async () => {
    await expect(
      listRecipes(null, answer(400, '{"error":"name: a recipe needs a name"}')),
    ).rejects.toThrow('name: a recipe needs a name');
    await expect(getRecipe(9, answer(404, '{"error":"no such recipe"}'))).rejects.toThrow(
      'no such recipe',
    );
    await expect(listCollections(answer(500, 'not json at all'))).rejects.toThrow(
      'The server answered 500.',
    );
  });
});

describe('writing a recipe', () => {
  it('posts it as JSON and reads back what was saved', async () => {
    const seen: { url: string; method?: string; body?: string }[] = [];
    const spy = (async (url: string, init?: RequestInit) => {
      seen.push({ url, method: init?.method, body: init?.body as string });
      return new Response('{"id":7,"name":"Toast"}', { status: 201 });
    }) as unknown as typeof fetch;
    const saved = await createRecipe(
      { name: 'Toast', serves: 2, minutes: 0, steps: [{ text: 'Toast it.' }] },
      spy,
    );
    expect(saved).toEqual({ id: 7, name: 'Toast' });
    expect(seen).toHaveLength(1);
    expect(seen[0].url).toBe('/api/recipes');
    expect(seen[0].method).toBe('POST');
    expect(JSON.parse(seen[0].body ?? '')).toEqual({
      name: 'Toast',
      serves: 2,
      minutes: 0,
      steps: [{ text: 'Toast it.' }],
    });
  });

  it('passes on the refusal in the server words', async () => {
    await expect(
      createRecipe(
        { name: '', serves: 2, minutes: 0, steps: [] },
        answer(400, '{"error":"name: a recipe needs a name"}'),
      ),
    ).rejects.toThrow('name: a recipe needs a name');
  });
});
