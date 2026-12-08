import { describe, expect, it } from 'vitest';
import { formatMinutes } from '../formatMinutes';

describe('formatMinutes', () => {
  it.each([
    [0, '0 min'],
    [45, '45 min'],
    [60, '1 h'],
    [90, '1 h 30 min'],
    [960, '16 h'],
    [-5, '0 min'],
  ])('%i minutes is %s', (minutes, text) => {
    expect(formatMinutes(minutes)).toBe(text);
  });
});
