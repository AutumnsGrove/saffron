import type { Policy } from '@autumnsgrove/shell';

export const policy: Policy = {
  cachePrefix: 'whisk-shell-',
  // Always data, never cache.
  dataPaths: ['/api', '/healthz'],
};
