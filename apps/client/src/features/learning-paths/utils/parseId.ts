/** Parses a positive integer route parameter, or returns null. */
export const parseId = (value: string | undefined): number | null => {
  if (value === undefined || !/^[1-9]\d*$/.test(value)) {
    return null;
  }
  const n = Number(value);
  return Number.isSafeInteger(n) ? n : null;
};
