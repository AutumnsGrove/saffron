import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

const at = '2026-12-29T12:00:00Z';

const cards = [
  {
    id: 1,
    name: 'Tomato butter beans',
    serves: 4,
    minutes: 35,
    source: 'link',
    collections: ['Weeknights'],
    created_at: at,
    updated_at: at,
  },
  {
    id: 2,
    name: 'Gran’s apple crumble',
    serves: 6,
    minutes: 60,
    source: 'written',
    collections: ['Baking'],
    created_at: at,
    updated_at: at,
  },
  {
    id: 3,
    name: 'Mushroom noodle soup',
    serves: 2,
    minutes: 0,
    source: 'written',
    collections: ['Soups'],
    created_at: at,
    updated_at: at,
  },
];

const shelves = [
  { name: 'Weeknights', count: 1 },
  { name: 'Baking', count: 1 },
  { name: 'Soups', count: 1 },
];

const tomato = {
  ...cards[0],
  source_url: 'https://example.com/tomato-butter-beans',
  ingredients: [
    { amount: 2, unit: 'tins', food: 'butter beans', text: '2 tins butter beans' },
    { amount: null, unit: '', food: 'salt', text: 'salt to taste' },
  ],
  steps: [
    { text: 'Chop the onion and slice the garlic.' },
    { text: 'Melt the butter and soften the onion.' },
  ],
};

// The API is stood up in the browser: these tests are about the screens.
async function mockBox(page: Page, box = cards, shelvesNow = shelves) {
  await page.route(/\/api\/recipes$/, (route) => route.fulfill({ json: box }));
  await page.route(/\/api\/recipes\?/, (route) => route.fulfill({ json: box }));
  await page.route(/\/api\/collections$/, (route) => route.fulfill({ json: shelvesNow }));
  await page.route(/\/api\/recipes\/1$/, (route) => route.fulfill({ json: tomato }));
  await page.route(/\/api\/recipes\/9$/, (route) =>
    route.fulfill({ status: 404, json: { error: 'no such recipe' } }),
  );
  await page.route(/\/api\/update$/, (route) =>
    route.fulfill({ json: { installed: false, pending: false } }),
  );
}

async function noAxeProblems(page: Page) {
  const report = await new AxeBuilder({ page })
    .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'])
    .analyze();
  expect(report.violations).toEqual([]);
}

test('the empty box says what to do', async ({ page }) => {
  await mockBox(page, [], []);
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'No recipes yet' })).toBeVisible();
  await expect(page.getByText('Paste a link to one you like, or write your own.')).toBeVisible();
  await noAxeProblems(page);
});

test('recipes show, search and filter by collection', async ({ page }) => {
  await mockBox(page);
  await page.goto('/');
  await expect(page.getByText('3 saved')).toBeVisible();
  const all = page.getByRole('link', {
    name: /Tomato butter beans|Gran’s apple crumble|Mushroom noodle soup/,
  });
  await expect(all).toHaveCount(3);
  await expect(page.getByRole('link', { name: /Tomato butter beans/ })).toContainText('35 min');

  await page.getByLabel('Search your recipes').fill('apple');
  await expect(all).toHaveCount(1);
  await expect(page.getByRole('link', { name: /Gran’s apple crumble/ })).toBeVisible();

  await page.getByLabel('Search your recipes').fill('zzz');
  await expect(page.getByText('No recipes match “zzz”.')).toBeVisible();

  await page.getByLabel('Search your recipes').fill('');
  const baking = page.getByRole('button', { name: /Baking/ });
  await baking.click();
  await expect(baking).toHaveAttribute('aria-pressed', 'true');
  await expect(all).toHaveCount(1);
  await expect(page.getByRole('link', { name: /Gran’s apple crumble/ })).toBeVisible();

  await page.getByRole('button', { name: /All/ }).click();
  await expect(all).toHaveCount(3);
  await noAxeProblems(page);
});

test('a recipe opens with its ingredients and its method', async ({ page }, testInfo) => {
  await mockBox(page);
  await page.goto('/');
  await page.getByRole('link', { name: /Tomato butter beans/ }).click();

  await expect(page).toHaveURL(/\/recipes\/1$/);
  await expect(page.getByRole('heading', { name: 'Tomato butter beans' })).toBeVisible();
  await expect(page.getByText('35 min · from a saved link')).toBeVisible();
  await expect(page.getByText('butter beans', { exact: true })).toBeVisible();
  await expect(page.getByText('2 tins')).toBeVisible();
  await expect(page.getByText('salt to taste')).toBeVisible();
  await noAxeProblems(page);

  // On a phone the two parts take turns; on a computer both are on the page.
  if (testInfo.project.name === 'phone') {
    await page.getByRole('button', { name: 'Method' }).click();
    await expect(page.getByRole('button', { name: 'Method' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    await expect(page.getByText('Chop the onion and slice the garlic.')).toBeVisible();
    await expect(page.getByText('2 tins')).toBeHidden();
  } else {
    await expect(page.getByText('Chop the onion and slice the garlic.')).toBeVisible();
  }

  await page.getByRole('link', { name: 'Recipes' }).click();
  await expect(page).toHaveURL(/\/$/);
  await expect(page.getByRole('heading', { name: 'Recipes' })).toBeVisible();
});

test('a recipe that is gone says so', async ({ page }) => {
  await mockBox(page);
  await page.goto('/recipes/9');
  await expect(page.getByText('No such recipe.')).toBeVisible();
  await expect(page.getByRole('link', { name: 'Recipes' })).toBeVisible();
  await noAxeProblems(page);
});

test('the tabs lead to the week, the list and the settings', async ({ page }) => {
  await mockBox(page);
  await page.goto('/');

  await page.getByRole('link', { name: 'Plan' }).click();
  await expect(page.getByRole('heading', { name: 'This week' })).toBeVisible();
  await noAxeProblems(page);

  await page.getByRole('link', { name: 'List' }).click();
  await expect(page.getByRole('heading', { name: 'Shopping list' })).toBeVisible();
  await noAxeProblems(page);

  await page.getByRole('link', { name: 'Settings' }).click();
  await expect(page.getByRole('heading', { name: 'Settings' })).toBeVisible();
  await expect(page.getByText('The updater is not installed.')).toBeVisible();
  await noAxeProblems(page);

  await page.getByRole('link', { name: 'Back' }).click();
  await expect(page.getByRole('heading', { name: 'Recipes' })).toBeVisible();
});

test('the server being away is said plainly', async ({ page }) => {
  await page.route(/\/api\//, (route) => route.abort());
  await page.goto('/');
  await expect(page.getByText('Could not reach the server.')).toBeVisible();
});
