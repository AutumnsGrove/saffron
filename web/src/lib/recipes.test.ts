import { describe, expect, it } from 'vitest';
import { coverFor } from './cover';
import {
  describeSource,
  filterRecipes,
  formatAmount,
  formatTime,
  ingredientParts,
  metaLine,
} from './recipes';
import type { RecipeSummary } from './api';

const card = (id: number, name: string, collections: string[]): RecipeSummary => ({
  id,
  name,
  serves: 4,
  minutes: 35,
  source: 'link',
  collections,
  created_at: '2026-12-29T00:00:00Z',
  updated_at: '2026-12-29T00:00:00Z',
});

describe('time and source', () => {
  it('says time the way a person would', () => {
    expect(formatTime(0)).toBe('');
    expect(formatTime(35)).toBe('35 min');
    expect(formatTime(60)).toBe('1 hr');
    expect(formatTime(90)).toBe('1 hr 30 min');
    expect(formatTime(120)).toBe('2 hr');
    expect(formatTime(-5)).toBe('');
  });

  it('names where a recipe came from', () => {
    expect(describeSource('link')).toBe('from a saved link');
    expect(describeSource('written')).toBe('written by you');
    expect(metaLine({ minutes: 35, source: 'link' })).toBe('35 min · from a saved link');
    expect(metaLine({ minutes: 0, source: 'written' })).toBe('written by you');
  });
});

describe('ingredient rows', () => {
  it('splits a line into name and amount', () => {
    expect(
      ingredientParts({
        amount: 2,
        unit: 'tins',
        food: 'butter beans',
        text: '2 tins butter beans',
      }),
    ).toEqual({
      name: 'butter beans',
      amount: '2 tins',
    });
    expect(ingredientParts({ amount: 1.5, unit: 'g', food: 'salt', text: '1.5 g salt' })).toEqual({
      name: 'salt',
      amount: '1.5 g',
    });
    expect(ingredientParts({ amount: 2, unit: '', food: 'onions', text: '2 onions' })).toEqual({
      name: 'onions',
      amount: '2',
    });
  });

  it('keeps a line with no number whole', () => {
    expect(
      ingredientParts({ amount: null, unit: '', food: 'salt', text: 'salt to taste' }),
    ).toEqual({
      name: 'salt to taste',
      amount: '',
    });
  });

  it('rounds amounts without noise', () => {
    expect(formatAmount(2)).toBe('2');
    expect(formatAmount(0.30000000000000004)).toBe('0.3');
    expect(formatAmount(1 / 3)).toBe('0.33');
  });
});

describe('filtering the box', () => {
  const recipes = [
    card(1, 'Tomato butter beans', ['Weeknights']),
    card(2, 'Lemon chicken traybake', ['Weeknights']),
    card(3, 'Gran’s apple crumble', ['Baking']),
  ];

  it('filters by a collection', () => {
    expect(filterRecipes(recipes, '', 'Weeknights').map((r) => r.id)).toEqual([1, 2]);
    expect(filterRecipes(recipes, '', 'Soups')).toEqual([]);
    expect(filterRecipes(recipes, '', null)).toHaveLength(3);
  });

  it('searches by name, ignoring case and spare spaces', () => {
    expect(filterRecipes(recipes, '  BEANS ', null).map((r) => r.id)).toEqual([1]);
    expect(filterRecipes(recipes, 'apple', 'Weeknights')).toEqual([]);
    expect(filterRecipes(recipes, 'zzz', null)).toEqual([]);
    expect(filterRecipes(recipes, '', null)).toHaveLength(3);
  });
});

describe('drawn covers', () => {
  it('gives a name the same colours every time, and not all the same', () => {
    expect(coverFor('Tomato butter beans')).toEqual(coverFor('  tomato butter beans '));
    const seen = new Set(
      [
        'Tomato beans',
        'Lemon traybake',
        'Mushroom soup',
        'Apple crumble',
        'Pea risotto',
        'Buns',
      ].map((n) => JSON.stringify(coverFor(n))),
    );
    expect(seen.size).toBeGreaterThan(1);
  });
});
