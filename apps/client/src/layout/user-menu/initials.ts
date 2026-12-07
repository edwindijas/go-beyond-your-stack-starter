const firstCodePoint = (value: string): string => Array.from(value)[0]?.toUpperCase() ?? '';

/** Display name: "first last" with empty parts omitted, or the email when both names are empty. */
export const displayName = (first: string, last: string, email: string): string => {
  const parts = [first.trim(), last.trim()].filter((part) => part !== '');
  return parts.length > 0 ? parts.join(' ') : email;
};

/** Uppercased first code point of each non-empty name, or of the email when both names are empty. */
export const initialsOf = (first: string, last: string, email: string): string => {
  const parts = [first.trim(), last.trim()].filter((part) => part !== '');
  if (parts.length === 0) {
    return firstCodePoint(email);
  }
  return parts.map(firstCodePoint).join('');
};
