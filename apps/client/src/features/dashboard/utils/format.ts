const MS_PER_DAY = 24 * 60 * 60 * 1000;

const startOfLocalDay = (d: Date): number => Date.UTC(d.getFullYear(), d.getMonth(), d.getDate());

/** Human wording for the last learning activity, by local calendar day. */
export const formatLastActivity = (iso: string | null, now: Date = new Date()): string => {
  if (iso === null) return 'No activity yet';
  const at = new Date(iso);
  if (Number.isNaN(at.getTime())) return 'No activity yet';
  const days = Math.round((startOfLocalDay(now) - startOfLocalDay(at)) / MS_PER_DAY);
  if (days <= 0) return 'Today';
  if (days === 1) return 'Yesterday';
  if (days < 7) return `${days} days ago`;
  return at.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
};

/** Short weekday name of a `YYYY-MM-DD` calendar day. */
export const weekdayLabel = (date: string): string => {
  const [y, m, d] = date.split('-').map(Number);
  if (!y || !m || !d) return date;
  return new Date(y, m - 1, d).toLocaleDateString('en-US', { weekday: 'short' });
};

export const plural = (n: number, noun: string): string => `${n} ${noun}${n === 1 ? '' : 's'}`;

export const statusLabel = {
  not_started: 'Not Started',
  in_progress: 'In Progress',
  completed: 'Completed',
} as const;
