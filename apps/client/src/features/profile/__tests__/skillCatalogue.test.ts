import { describe, expect, it } from 'vitest';
import type { AvailableSkill } from '../schemas/profileSchemas';
import {
  POPULAR_SKILL_NAMES,
  buildSections,
  categoryHeading,
  categoryLabel,
  searchSkills,
} from '../skillCatalogue';

const skill = (id: number, name: string, type: string): AvailableSkill => ({ id, name, type });

const catalogue = [
  skill(1, 'Angular', 'framework'),
  skill(2, 'Docker', 'tool'),
  skill(3, 'Git', 'tool'),
  skill(4, 'Golang', 'language'),
  skill(5, 'React.js', 'framework'),
  skill(6, 'Vue.js', 'framework'),
];

describe('searchSkills', () => {
  it('matches case-insensitively on any part of the name', () => {
    expect(searchSkills(catalogue, 'REACT').map((s) => s.name)).toEqual(['React.js']);
    expect(searchSkills(catalogue, '.js').map((s) => s.name)).toEqual(['React.js', 'Vue.js']);
  });

  it('ignores surrounding whitespace and returns everything for an empty query', () => {
    expect(searchSkills(catalogue, '  git ')).toHaveLength(1);
    expect(searchSkills(catalogue, '')).toHaveLength(catalogue.length);
  });
});

describe('buildSections', () => {
  it('lists popular skills first, in popular order, then one section per type', () => {
    const sections = buildSections(catalogue);
    expect(sections.map((s) => s.title)).toEqual(['Popular skills', 'Frameworks', 'Tools']);
    expect(sections[0].skills.map((s) => s.name)).toEqual(['React.js', 'Golang', 'Docker']);
    expect(sections[1].skills.map((s) => s.name)).toEqual(['Angular', 'Vue.js']);
    expect(sections[2].skills.map((s) => s.name)).toEqual(['Git']);
  });

  it('omits the popular section when none of the popular skills are available', () => {
    expect(buildSections([skill(1, 'Angular', 'framework')]).map((s) => s.title)).toEqual([
      'Frameworks',
    ]);
  });

  it('returns no sections for an empty catalogue', () => {
    expect(buildSections([])).toEqual([]);
  });

  it('only names skills that exist in the catalogue', () => {
    const names = new Set(catalogue.map((s) => s.name));
    const listed = buildSections(catalogue).flatMap((s) => s.skills.map((x) => x.name));
    expect(listed.every((name) => names.has(name))).toBe(true);
    expect(POPULAR_SKILL_NAMES).toContain('React.js');
  });
});

describe('category labels', () => {
  it('uses known plurals and falls back to adding an s', () => {
    expect(categoryHeading('library')).toBe('Libraries');
    expect(categoryHeading('widget')).toBe('Widgets');
    expect(categoryLabel('framework')).toBe('Framework');
  });
});
