import { useEffect, useRef, type RefObject } from 'react';

/**
 * Calls `close` when a pointerdown lands outside `ref.current`.
 * The document listener exists only while `open` is true.
 */
export const useDismiss = (
  ref: RefObject<HTMLElement | null>,
  open: boolean,
  close: () => void,
): void => {
  const closeRef = useRef(close);
  useEffect(() => {
    closeRef.current = close;
  });

  useEffect(() => {
    if (!open) return undefined;

    const onPointerDown = (event: PointerEvent) => {
      const el = ref.current;
      if (el && event.target instanceof Node && !el.contains(event.target)) {
        closeRef.current();
      }
    };

    document.addEventListener('pointerdown', onPointerDown);
    return () => document.removeEventListener('pointerdown', onPointerDown);
  }, [ref, open]);
};
