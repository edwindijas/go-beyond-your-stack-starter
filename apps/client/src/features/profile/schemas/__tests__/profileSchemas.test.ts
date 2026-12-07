import { describe, expect, it } from 'vitest';
import {
  addSkillSchema,
  availableSkillSchema,
  editProfileSchema,
  profileSchema,
  skillLevelSchema,
  updateSkillSchema,
} from '../profileSchemas';

const entry = {
  id: 'b3b0c0de-0000-4000-8000-000000000000',
  skill: { id: 3, name: 'Go', type: 'language' },
  skill_level: 'basic',
  locked: false,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
};

describe('profileSchema', () => {
  it('accepts a profile with skills and a null username', () => {
    const parsed = profileSchema.parse({
      first_name: 'Edwin',
      last_name: 'C',
      username: null,
      email: 'e@x.com',
      skills: [entry],
    });
    expect(parsed.skills).toHaveLength(1);
  });

  it('rejects an unknown skill level', () => {
    const result = profileSchema.safeParse({
      first_name: 'a',
      last_name: 'b',
      username: null,
      email: 'e@x.com',
      skills: [{ ...entry, skill_level: 'expert' }],
    });
    expect(result.success).toBe(false);
  });

  it('rejects a missing skills array', () => {
    const result = profileSchema.safeParse({
      first_name: 'a',
      last_name: 'b',
      username: null,
      email: 'e@x.com',
    });
    expect(result.success).toBe(false);
  });
});

describe('availableSkillSchema', () => {
  it('accepts id, name and type', () => {
    expect(availableSkillSchema.safeParse({ id: 1, name: 'Go', type: 'language' }).success).toBe(
      true,
    );
  });
});

describe('level schemas', () => {
  it('accepts the three levels only', () => {
    for (const level of ['basic', 'intermediate', 'advanced']) {
      expect(skillLevelSchema.safeParse(level).success).toBe(true);
    }
    expect(skillLevelSchema.safeParse('beginner').success).toBe(false);
  });

  it('validates add and update bodies', () => {
    expect(addSkillSchema.safeParse({ skill_id: 2, skill_level: 'advanced' }).success).toBe(true);
    expect(addSkillSchema.safeParse({ skill_id: 0, skill_level: 'basic' }).success).toBe(false);
    expect(updateSkillSchema.safeParse({ skill_level: 'nope' }).success).toBe(false);
  });
});

describe('editProfileSchema', () => {
  it('trims all fields', () => {
    const parsed = editProfileSchema.parse({
      first_name: '  Ann ',
      last_name: ' Lee',
      username: '  ann_l ',
    });
    expect(parsed).toEqual({ first_name: 'Ann', last_name: 'Lee', username: 'ann_l' });
  });

  it('allows an empty username', () => {
    const parsed = editProfileSchema.parse({ first_name: 'A', last_name: 'B', username: '   ' });
    expect(parsed.username).toBe('');
  });

  it('rejects blank names with a message on the field', () => {
    const result = editProfileSchema.safeParse({ first_name: ' ', last_name: 'B', username: '' });
    expect(result.success).toBe(false);
    expect(result.error?.issues[0]?.path).toEqual(['first_name']);
  });

  it('rejects names over 100 characters', () => {
    const result = editProfileSchema.safeParse({
      first_name: 'a'.repeat(101),
      last_name: 'B',
      username: '',
    });
    expect(result.success).toBe(false);
  });

  it('rejects short or invalid usernames', () => {
    for (const username of ['ab', 'has space', 'bad!', 'a'.repeat(101)]) {
      const result = editProfileSchema.safeParse({ first_name: 'A', last_name: 'B', username });
      expect(result.success).toBe(false);
    }
  });
});
