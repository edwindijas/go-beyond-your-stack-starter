import { describe, expect, it } from 'vitest';
import {
  buildParentNameLookup,
  getParentName,
  groupByLevel,
  type GroupableConcept,
} from '../groupByLevel';

const make = (
  id: number,
  level: GroupableConcept['level'],
  learning_status: string,
  parent_id: number | null = null,
): GroupableConcept => ({ id, name: `c${id}`, level, parent_id, learning_status });

describe('groupByLevel', () => {
  it('returns empty groups for no concepts', () => {
    expect(groupByLevel([])).toEqual({ basic: [], intermediate: [], advanced: [] });
  });

  it('groups by level and puts non-ignore first, keeping original order', () => {
    const input = [
      make(1, 'basic', 'ignore'),
      make(2, 'basic', 'new'),
      make(3, 'advanced', 'ignore'),
      make(4, 'basic', 'adapt_and_fill_gaps'),
      make(5, 'basic', 'ignore'),
      make(6, 'intermediate', 'new'),
    ];
    const result = groupByLevel(input);
    expect(result.basic.map((c) => c.id)).toEqual([2, 4, 1, 5]);
    expect(result.intermediate.map((c) => c.id)).toEqual([6]);
    expect(result.advanced.map((c) => c.id)).toEqual([3]);
  });

  it('does not mutate the input', () => {
    const input = [make(1, 'basic', 'ignore'), make(2, 'basic', 'new')];
    groupByLevel(input);
    expect(input.map((c) => c.id)).toEqual([1, 2]);
  });
});

describe('parent name lookup', () => {
  const concepts = [
    make(1, 'basic', 'new'),
    make(2, 'basic', 'new', 1),
    make(3, 'basic', 'new', 99),
  ];
  const lookup = buildParentNameLookup(concepts);

  it('returns the parent name', () => {
    expect(getParentName(concepts[1], lookup)).toBe('c1');
  });

  it('returns undefined without a parent or for an unknown parent', () => {
    expect(getParentName(concepts[0], lookup)).toBeUndefined();
    expect(getParentName(concepts[2], lookup)).toBeUndefined();
  });
});
