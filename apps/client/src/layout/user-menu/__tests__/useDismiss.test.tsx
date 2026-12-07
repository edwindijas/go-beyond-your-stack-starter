import { useRef } from 'react';
import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useDismiss } from '../useDismiss';

const Harness = ({ open, close }: { open: boolean; close: () => void }) => {
  const ref = useRef<HTMLDivElement>(null);
  useDismiss(ref, open, close);
  return (
    <div>
      <div ref={ref} data-testid="inside">
        <button type="button">inner</button>
      </div>
      <p data-testid="outside">outside</p>
    </div>
  );
};

describe('useDismiss', () => {
  it('closes on pointerdown outside the element', () => {
    const close = vi.fn();
    render(<Harness open close={close} />);
    fireEvent.pointerDown(screen.getByTestId('outside'));
    expect(close).toHaveBeenCalledTimes(1);
  });

  it('ignores pointerdown inside the element', () => {
    const close = vi.fn();
    render(<Harness open close={close} />);
    fireEvent.pointerDown(screen.getByRole('button', { name: 'inner' }));
    expect(close).not.toHaveBeenCalled();
  });

  it('registers no listener while closed', () => {
    const close = vi.fn();
    const add = vi.spyOn(document, 'addEventListener');
    render(<Harness open={false} close={close} />);
    fireEvent.pointerDown(screen.getByTestId('outside'));
    expect(close).not.toHaveBeenCalled();
    expect(add).not.toHaveBeenCalledWith('pointerdown', expect.any(Function));
    add.mockRestore();
  });

  it('removes the listener when closed or unmounted', () => {
    const close = vi.fn();
    const { rerender, unmount } = render(<Harness open close={close} />);
    rerender(<Harness open={false} close={close} />);
    fireEvent.pointerDown(document.body);
    expect(close).not.toHaveBeenCalled();

    rerender(<Harness open close={close} />);
    const remove = vi.spyOn(document, 'removeEventListener');
    unmount();
    expect(remove).toHaveBeenCalledWith('pointerdown', expect.any(Function));
    remove.mockRestore();
  });
});
