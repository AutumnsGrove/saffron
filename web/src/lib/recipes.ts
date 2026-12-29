import type { Ingredient, RecipeSummary } from './api';

// "35 min", "1 hr", "1 hr 30 min"; nothing when the time is unknown.
export function formatTime(minutes: number): string {
  if (!Number.isFinite(minutes) || minutes <= 0) return '';
  const m = Math.round(minutes);
  if (m < 60) return `${m} min`;
  const hours = Math.floor(m / 60);
  const rest = m % 60;
  return rest === 0 ? `${hours} hr` : `${hours} hr ${rest} min`;
}

// Where a recipe came from, in the words on the page.
export function describeSource(source: RecipeSummary['source']): string {
  return source === 'link' ? 'from a saved link' : 'written by you';
}

// The line under a recipe's name: "35 min · from a saved link".
export function metaLine(recipe: Pick<RecipeSummary, 'minutes' | 'source'>): string {
  return [formatTime(recipe.minutes), describeSource(recipe.source)].filter(Boolean).join(' · ');
}

// The name and the amount shown side by side in an ingredient row.
export function ingredientParts(item: Ingredient): { name: string; amount: string } {
  // A line with no number ("salt to taste") stays whole, so nothing is lost.
  if (item.amount === null) return { name: item.text || item.food, amount: '' };
  const amount = [formatAmount(item.amount), item.unit.trim()].filter(Boolean).join(' ');
  return { name: item.food || item.text, amount };
}

// A number without noise: 2 stays 2, 1.5 stays 1.5, 0.333 becomes 0.33.
export function formatAmount(amount: number): string {
  return String(Math.round(amount * 100) / 100);
}

// The recipes a search and a collection leave showing.
export function filterRecipes(
  recipes: RecipeSummary[],
  term: string,
  collection: string | null,
): RecipeSummary[] {
  const needle = term.trim().toLowerCase();
  return recipes.filter(
    (r) =>
      (collection === null || r.collections.includes(collection)) &&
      (needle === '' || r.name.toLowerCase().includes(needle)),
  );
}
