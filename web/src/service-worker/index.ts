// The house shell worker (project-start 2.16). Never hand-write cache rules here.
import { version } from '$app/env';
import { assets, immutable } from '$app/manifest';
import { shellWorker } from '@autumnsgrove/shell';
import { policy } from '../lib/shell';

shellWorker({ ...policy, version, immutable, assets });
