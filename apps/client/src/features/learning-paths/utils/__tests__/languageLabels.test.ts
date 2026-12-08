import { describe, expect, it } from 'vitest';
import { languageLabel } from '../languageLabels';

describe('languageLabel', () => {
  it('maps known ids', () => {
    expect(languageLabel('cpp')).toBe('C++');
    expect(languageLabel('go')).toBe('Go');
  });
  it('falls back to the id', () => {
    expect(languageLabel('zig')).toBe('zig');
  });
});
