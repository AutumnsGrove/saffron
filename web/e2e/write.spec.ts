import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

const at = '2026-12-29T12:00:00Z';

type Posted = {
  name: string;
  serves: number;
  minutes: number;
  steps: { text: string }[];
};

async function mockWrite(page: Page, options: { fail?: number } = {}) {
  const posted: Posted[] = [];
  await page.route(/\/api\/collections$/, (route) => route.fulfill({ json: [] }));
  await page.route(/\/api\/recipes\/1$/, (route) =>
    route.fulfill({ status: 404, json: { error: 'no such recipe' } }),
  );
  await page.route(/\/api\/recipes\/7$/, (route) =>
    route.fulfill({
      json: {
        id: 7,
        name: 'Toast',
        serves: 2,
        minutes: 5,
        source: 'written',
        collections: [],
        ingredients: [],
        steps: [{ text: 'Toast the bread.' }, { text: 'Simmer.' }],
        created_at: at,
        updated_at: at,
      },
    }),
  );
  await page.route(/\/api\/recipes$/, async (route) => {
    if (route.request().method() !== 'POST') {
      await route.fulfill({ json: [] });
      return;
    }
    const body = route.request().postDataJSON() as Posted;
    posted.push(body);
    if (options.fail) {
      await route.fulfill({
        status: options.fail,
        json: { error: 'the recipe box could not answer' },
      });
      return;
    }
    await route.fulfill({
      status: 201,
      headers: { Location: '/api/recipes/7' },
      json: {
        id: 7,
        name: body.name,
        serves: body.serves,
        minutes: body.minutes,
        source: 'written',
        collections: [],
        ingredients: [],
        steps: body.steps,
        created_at: at,
        updated_at: at,
      },
    });
  });
  return posted;
}

test('writing a recipe saves it, drops blank steps and opens it', async ({ page }, testInfo) => {
  const posted = await mockWrite(page);
  await page.goto('/');
  await page.getByRole('link', { name: 'Add a recipe' }).first().click();
  await expect(page).toHaveURL(/\/write$/);
  await expect(page.getByRole('heading', { name: 'Write a recipe' })).toBeVisible();
  await expect(page.getByText('Only the name is needed.')).toBeVisible();

  const report = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa']).analyze();
  expect(report.violations).toEqual([]);

  await page.getByLabel('Name').fill('Toast');
  await page.getByLabel('Serves').fill('2');
  await page.getByLabel('Time').fill('5');
  await page.getByLabel('Step 1').fill('Toast the bread.');
  await page.getByRole('button', { name: 'Add a step' }).click();
  await page.getByLabel('Step 2').fill('Simmer.');
  await page.getByRole('button', { name: 'Add a step' }).click();
  await page.getByRole('button', { name: 'Save recipe' }).click();

  await expect(page).toHaveURL(/\/recipes\/7$/);
  await expect(page.getByRole('heading', { name: 'Toast' })).toBeVisible();
  await expect(page.getByText('5 min · written by you')).toBeVisible();
  if (testInfo.project.name === 'phone') {
    await page.getByRole('button', { name: 'Method' }).click();
  }
  await expect(page.getByText('Toast the bread.')).toBeVisible();

  expect(posted).toEqual([
    {
      name: 'Toast',
      serves: 2,
      minutes: 5,
      steps: [{ text: 'Toast the bread.' }, { text: 'Simmer.' }],
    },
  ]);
});

test('a recipe with only a name is enough', async ({ page }) => {
  const posted = await mockWrite(page);
  await page.goto('/write');
  await page.getByLabel('Name').fill('Toast');
  await page.getByRole('button', { name: 'Save recipe' }).click();
  await expect(page).toHaveURL(/\/recipes\/7$/);
  expect(posted[0]).toEqual({ name: 'Toast', serves: 4, minutes: 0, steps: [] });
});

test('an empty name is refused before anything is sent', async ({ page }) => {
  const posted = await mockWrite(page);
  await page.goto('/write');
  await page.getByRole('button', { name: 'Save recipe' }).click();
  await expect(page.getByRole('alert')).toHaveText('Add a name for the recipe.');
  await expect(page).toHaveURL(/\/write$/);
  expect(posted).toEqual([]);
});

test('bad serves and time are refused in words', async ({ page }) => {
  const posted = await mockWrite(page);
  await page.goto('/write');
  await page.getByLabel('Name').fill('Toast');
  await page.getByLabel('Serves').fill('0');
  await page.getByRole('button', { name: 'Save recipe' }).click();
  await expect(page.getByRole('alert')).toHaveText('Serves is a whole number from 1 to 99.');

  await page.getByLabel('Serves').fill('2');
  await page.getByLabel('Time').fill('soon');
  await page.getByRole('button', { name: 'Save recipe' }).click();
  await expect(page.getByRole('alert')).toHaveText('Time is a number of minutes.');
  expect(posted).toEqual([]);
});

test('the server refusing to save is said plainly', async ({ page }) => {
  await mockWrite(page, { fail: 500 });
  await page.goto('/write');
  await page.getByLabel('Name').fill('Toast');
  await page.getByRole('button', { name: 'Save recipe' }).click();
  await expect(page.getByRole('alert')).toHaveText('the recipe box could not answer');
  await expect(page).toHaveURL(/\/write$/);
  await expect(page.getByRole('button', { name: 'Save recipe' })).toBeEnabled();
});

test('cancel leaves without saving', async ({ page }) => {
  const posted = await mockWrite(page);
  await page.goto('/write');
  await page.getByLabel('Name').fill('Toast');
  await page.getByRole('link', { name: 'Cancel' }).click();
  await expect(page).toHaveURL(/\/$/);
  expect(posted).toEqual([]);
});
