import { useCallback, useReducer } from 'react';
import { draftOf, draftsReducer, initialDrafts, initialLanguage } from '../utils/drafts';

/** Per-language code drafts held in React state only. */
export const useDrafts = (languages: readonly string[], reference: string | null | undefined) => {
  const [state, dispatch] = useReducer(draftsReducer, undefined, () =>
    initialDrafts(initialLanguage(languages, reference)),
  );
  const edit = useCallback((text: string) => dispatch({ type: 'edit', text }), []);
  const switchLanguage = useCallback(
    (language: string) => dispatch({ type: 'switchLanguage', language }),
    [],
  );
  const load = useCallback(
    (language: string, code: string) => dispatch({ type: 'load', language, code }),
    [],
  );
  return { language: state.language, code: draftOf(state), edit, switchLanguage, load };
};
