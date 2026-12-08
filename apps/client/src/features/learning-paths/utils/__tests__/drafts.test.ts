import { describe, expect, it } from 'vitest';
import { draftOf, draftsReducer, initialDrafts, initialLanguage } from '../drafts';

describe('initialLanguage', () => {
  it('prefers the reference language', () => {
    expect(initialLanguage(['python', 'go'], 'go')).toBe('go');
  });
  it('falls back to the first language', () => {
    expect(initialLanguage(['python', 'go'], 'java')).toBe('python');
    expect(initialLanguage(['python', 'go'], '')).toBe('python');
    expect(initialLanguage(['python', 'go'], null)).toBe('python');
  });
});

describe('draftsReducer', () => {
  it('keeps drafts per language', () => {
    let s = initialDrafts('python');
    s = draftsReducer(s, { type: 'edit', text: 'a' });
    s = draftsReducer(s, { type: 'switchLanguage', language: 'go' });
    expect(draftOf(s)).toBe('');
    s = draftsReducer(s, { type: 'edit', text: 'b' });
    s = draftsReducer(s, { type: 'switchLanguage', language: 'python' });
    expect(draftOf(s)).toBe('a');
  });

  it('applies load before the first edit only', () => {
    let s = initialDrafts('python');
    s = draftsReducer(s, { type: 'load', language: 'go', code: 'x' });
    expect(s.language).toBe('go');
    expect(draftOf(s)).toBe('x');
    s = draftsReducer(s, { type: 'load', language: 'python', code: 'y' });
    expect(s.language).toBe('go');
    expect(draftOf(s)).toBe('x');
  });

  it('ignores load after an edit', () => {
    let s = initialDrafts('python');
    s = draftsReducer(s, { type: 'edit', text: 'mine' });
    s = draftsReducer(s, { type: 'load', language: 'python', code: 'old' });
    expect(draftOf(s)).toBe('mine');
  });
});
