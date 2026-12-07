import { describe, expect, it } from 'vitest';
import { displayName, initialsOf } from '../initials';

describe('email fallback', () => {
  it('uses the email when both names are empty', () => {
    expect(displayName('', '', 'ada@example.com')).toBe('ada@example.com');
    expect(initialsOf('', '', 'ada@example.com')).toBe('A');
  });

  it('uses the email when both names are whitespace only', () => {
    expect(displayName('  ', '\t\n', 'zed@example.com')).toBe('zed@example.com');
    expect(initialsOf('  ', '\t\n', 'zed@example.com')).toBe('Z');
  });

  it('does not fall back when only one name is present', () => {
    expect(displayName('Ada', ' ', 'x@example.com')).toBe('Ada');
    expect(initialsOf('Ada', ' ', 'x@example.com')).toBe('A');
  });
});

describe('surrogate-pair names', () => {
  it('keeps an emoji first letter whole', () => {
    expect(initialsOf('😀smile', '', 'x@example.com')).toBe('😀');
  });

  it('keeps astral characters whole in both names', () => {
    expect(initialsOf('𠮷野', '😀face', 'x@example.com')).toBe('𠮷😀');
  });

  it('uppercases an astral cased letter as one code point', () => {
    // U+10428 DESERET SMALL LETTER LONG I -> U+10400
    expect(initialsOf('\u{10428}a', '', 'x@example.com')).toBe('\u{10400}');
  });

  it('keeps an astral first letter in the email fallback', () => {
    expect(initialsOf('', '', '😀@example.com')).toBe('😀');
  });
});
