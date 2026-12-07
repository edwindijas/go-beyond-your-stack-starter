import { describe, expect, it } from 'vitest';
import { skillLevels } from '../skillLevels';

describe('skillLevels', () => {
  it('lists basic, intermediate and advanced with their labels, in order', () => {
    expect(skillLevels).toEqual([
      { value: 'basic', label: 'Basic' },
      { value: 'intermediate', label: 'Intermediate' },
      { value: 'advanced', label: 'Advanced' },
    ]);
  });

  it('uses distinct values and labels', () => {
    expect(new Set(skillLevels.map((l) => l.value)).size).toBe(3);
    expect(new Set(skillLevels.map((l) => l.label)).size).toBe(3);
  });
});
