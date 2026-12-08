import { describe, expect, it } from 'vitest';
import { formatLastActivity, plural, weekdayLabel } from '../format';

describe('formatLastActivity', () => {
  const now = new Date(2026, 4, 13, 15, 0, 0); // local time

  it('says there is no activity without a timestamp', () => {
    expect(formatLastActivity(null, now)).toBe('No activity yet');
    expect(formatLastActivity('not a date', now)).toBe('No activity yet');
  });

  it('uses local calendar days', () => {
    expect(formatLastActivity(new Date(2026, 4, 13, 0, 5).toISOString(), now)).toBe('Today');
    expect(formatLastActivity(new Date(2026, 4, 12, 23, 55).toISOString(), now)).toBe('Yesterday');
    expect(formatLastActivity(new Date(2026, 4, 10, 9, 0).toISOString(), now)).toBe('3 days ago');
  });

  it('shows a date after a week', () => {
    expect(formatLastActivity(new Date(2026, 3, 1, 9, 0).toISOString(), now)).toBe('Apr 1, 2026');
  });
});

describe('weekdayLabel', () => {
  it('names the weekday of a calendar day', () => {
    expect(weekdayLabel('2026-05-11')).toBe('Mon');
    expect(weekdayLabel('2026-05-17')).toBe('Sun');
  });
});

describe('plural', () => {
  it('pluralises by count', () => {
    expect(plural(1, 'day')).toBe('1 day');
    expect(plural(0, 'day')).toBe('0 days');
  });
});
