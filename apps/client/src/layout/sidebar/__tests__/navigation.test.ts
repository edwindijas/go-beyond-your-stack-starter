import { describe, expect, it } from 'vitest';
import { navEntries } from '../navigation';

describe('navEntries', () => {
  it('lists the six entries in order with their routes', () => {
    expect(navEntries.map(({ label, to }) => ({ label, to }))).toEqual([
      { label: 'Overview', to: '/dashboard' },
      { label: 'My Skills', to: '/skills' },
      { label: 'Learning Paths', to: '/learning-paths' },
      { label: 'Skill Gap', to: '/skill-gap' },
      { label: 'Assessments', to: '/assessments' },
      { label: 'Progress', to: '/progress' },
    ]);
  });

  it('gives every entry an icon component and a unique route', () => {
    for (const entry of navEntries) {
      expect(typeof entry.Icon).toBe('function');
    }
    expect(new Set(navEntries.map((e) => e.to)).size).toBe(navEntries.length);
  });
});
