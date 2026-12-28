import { describe, expect, it } from 'vitest';
import { askUpdate, describeUpdate, updateState } from './api';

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
