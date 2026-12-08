export interface DraftsState {
  language: string;
  drafts: Record<string, string>;
  /** True after the first edit or load. A later load is ignored. */
  settled: boolean;
}

export type DraftsAction =
  | { type: 'edit'; text: string }
  | { type: 'switchLanguage'; language: string }
  | { type: 'load'; language: string; code: string };

/** The reference language when it is listed, otherwise the first language. */
export const initialLanguage = (
  languages: readonly string[],
  reference: string | null | undefined,
): string => {
  if (reference && languages.includes(reference)) {
    return reference;
  }
  return languages[0] ?? '';
};

/**
 * The one language a task is solved in: the language of the path when the task offers it,
 * otherwise the task's initial language.
 */
export const lockedLanguage = (
  languages: readonly string[],
  pathLanguage: string,
  reference: string | null | undefined,
): string =>
  pathLanguage && languages.includes(pathLanguage)
    ? pathLanguage
    : initialLanguage(languages, reference);

export const initialDrafts = (language: string): DraftsState => ({
  language,
  drafts: {},
  settled: false,
});

export const draftsReducer = (state: DraftsState, action: DraftsAction): DraftsState => {
  switch (action.type) {
    case 'edit':
      return {
        ...state,
        settled: true,
        drafts: { ...state.drafts, [state.language]: action.text },
      };
    case 'switchLanguage':
      return { ...state, language: action.language };
    case 'load':
      if (state.settled) {
        return state;
      }
      return {
        language: action.language,
        drafts: { ...state.drafts, [action.language]: action.code },
        settled: true,
      };
  }
};

export const draftOf = (state: DraftsState): string => state.drafts[state.language] ?? '';
