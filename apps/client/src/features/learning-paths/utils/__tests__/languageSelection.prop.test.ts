// Feature: task-workspace-redesign, Property 10: Language selector and initial language
// Validates: Requirements 10.1, 10.2, 10.3, 10.4
// Only the initial-language half is covered here. The selector-options half
// belongs to the LanguageSelector component (task 10.6), which does not exist yet.
import fc from 'fast-check';
import { describe, it } from 'vitest';
import { initialLanguage, lockedLanguage } from '../drafts';

const language = fc.string({ minLength: 1, maxLength: 8 });
const languages = fc.uniqueArray(language, { minLength: 1, maxLength: 8 });

describe('Property 10: initial language', () => {
  it('is the reference when listed, otherwise the first language', () => {
    fc.assert(
      fc.property(languages, language, (list, reference) => {
        const expected = list.includes(reference) ? reference : list[0];
        return initialLanguage(list, reference) === expected;
      }),
      { numRuns: 100 },
    );
  });

  it('returns the reference for any listed reference', () => {
    fc.assert(
      fc.property(
        languages.chain((list) => fc.tuple(fc.constant(list), fc.constantFrom(...list))),
        ([list, reference]) => initialLanguage(list, reference) === reference,
      ),
      { numRuns: 100 },
    );
  });
});

describe('locked language', () => {
  it('is the path language when listed, otherwise the initial language', () => {
    fc.assert(
      fc.property(languages, language, language, (list, path, reference) => {
        const expected = list.includes(path) ? path : initialLanguage(list, reference);
        return lockedLanguage(list, path, reference) === expected;
      }),
      { numRuns: 100 },
    );
  });
  it('is always one of the task languages', () => {
    fc.assert(
      fc.property(languages, fc.string(), fc.option(language), (list, path, reference) =>
        list.includes(lockedLanguage(list, path, reference)),
      ),
      { numRuns: 100 },
    );
  });
});
