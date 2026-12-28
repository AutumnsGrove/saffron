import { shellConformance } from '@autumnsgrove/shell/conformance';
import { describe, expect, it } from 'vitest';
import { policy } from './shell';

describe('the shell cache', () => {
  for (const { name, fn } of shellConformance(policy)) it(name, fn);

  // A privacy decision, pinned: your data lives under /api and are never cached.
  it('treats /api and /healthz as data', () => {
    expect(policy.dataPaths).toEqual(['/api', '/healthz']);
  });
});
