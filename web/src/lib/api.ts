// The one typed client. Components never call fetch.
export type UpdateState = {
  installed: boolean;
  pending: boolean;
  available?: { update_available: boolean; latest: string };
  result?: { status: 'ok' | 'failed' | 'skipped'; detail: string };
};

export async function updateState(get: typeof fetch = fetch): Promise<UpdateState> {
  const res = await get('/api/update');
  if (!res.ok) throw new Error(`The server answered ${res.status}.`);
  return (await res.json()) as UpdateState;
}

export async function askUpdate(what: 'check' | 'apply', get: typeof fetch = fetch): Promise<void> {
  const res = await get(`/api/update/${what}`, { method: 'POST' });
  if (!res.ok) throw new Error(`The server answered ${res.status}.`);
}

export function describeUpdate(s: UpdateState): string {
  if (!s.installed) return 'The updater is not installed.';
  if (s.pending) return 'An update is waiting to run.';
  if (s.result?.status === 'failed') return `The last update failed: ${s.result.detail}`;
  if (s.available?.update_available) return 'A new version is available.';
  if (s.available) return 'You have the newest version.';
  return 'Not checked yet.';
}

export type Source = 'written' | 'link';

export type Ingredient = {
  amount: number | null;
  unit: string;
  food: string;
  text: string;
};

export type Step = { text: string };

export type RecipeSummary = {
  id: number;
  name: string;
  serves: number;
  minutes: number;
  source: Source;
  photo?: string;
  collections: string[];
  created_at: string;
  updated_at: string;
};

export type Recipe = RecipeSummary & {
  source_url?: string;
  ingredients: Ingredient[];
  steps: Step[];
};

export type Collection = { name: string; count: number };

// The server answers bad requests with {"error": "..."} in plain words; show those words.
async function failure(res: Response): Promise<Error> {
  let message = `The server answered ${res.status}.`;
  try {
    const body = (await res.json()) as { error?: string };
    if (body.error) message = body.error;
  } catch {
    // Not JSON: keep the status.
  }
  return new Error(message);
}

async function answer<T>(res: Response): Promise<T> {
  if (!res.ok) throw await failure(res);
  return (await res.json()) as T;
}

export function listRecipes(collection: string | null = null, get: typeof fetch = fetch) {
  const query = collection ? `?collection=${encodeURIComponent(collection)}` : '';
  return get(`/api/recipes${query}`).then((res) => answer<RecipeSummary[]>(res));
}

export function listCollections(get: typeof fetch = fetch) {
  return get('/api/collections').then((res) => answer<Collection[]>(res));
}

export function getRecipe(id: number, get: typeof fetch = fetch) {
  return get(`/api/recipes/${id}`).then((res) => answer<Recipe>(res));
}

// What a new recipe carries. Only the name is needed: the server fills in the rest.
export type NewRecipe = {
  name: string;
  serves: number;
  minutes: number;
  steps: Step[];
  ingredients?: Ingredient[];
  source?: Source;
  source_url?: string;
  collections?: string[];
};

export function createRecipe(recipe: NewRecipe, get: typeof fetch = fetch) {
  return get('/api/recipes', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(recipe),
  }).then((res) => answer<Recipe>(res));
}
