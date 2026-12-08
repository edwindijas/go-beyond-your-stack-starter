import { useEffect, useState } from 'react';

const supported = (): boolean =>
  typeof window !== 'undefined' && typeof window.matchMedia === 'function';

/** True while the media query matches. It is false where `matchMedia` does not exist. */
export const useMediaQuery = (query: string): boolean => {
  const [matches, setMatches] = useState(() =>
    supported() ? window.matchMedia(query).matches : false,
  );
  useEffect(() => {
    if (!supported()) return;
    const list = window.matchMedia(query);
    const onChange = () => setMatches(list.matches);
    onChange();
    list.addEventListener('change', onChange);
    return () => list.removeEventListener('change', onChange);
  }, [query]);
  return matches;
};
