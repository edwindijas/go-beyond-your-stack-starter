import { useState } from 'react';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { vi } from 'vitest';
import { theme } from '@/theme';
import { Modal } from '../Modal';

const renderModal = (props: Partial<React.ComponentProps<typeof Modal>> = {}) => {
  const onClose = props.onClose ?? vi.fn();
  render(
    <ThemeProvider theme={theme}>
      <Modal open title="Edit thing" onClose={onClose} {...props}>
        <input aria-label="first" />
        <input aria-label="second" />
      </Modal>
    </ThemeProvider>,
  );
  return onClose;
};

describe('Modal', () => {
  it('renders nothing when closed', () => {
    renderModal({ open: false });
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('exposes dialog semantics named by its title', () => {
    renderModal();
    const dialog = screen.getByRole('dialog', { name: 'Edit thing' });
    expect(dialog).toHaveAttribute('aria-modal', 'true');
  });

  it('describes the dialog with the description', () => {
    renderModal({ description: 'Pick a few things.' });
    expect(screen.getByRole('dialog', { name: 'Edit thing' })).toHaveAccessibleDescription(
      'Pick a few things.',
    );
  });

  it('moves focus into the modal on open', () => {
    renderModal();
    expect(screen.getByLabelText('first')).toHaveFocus();
  });

  it('keeps Tab and Shift+Tab inside the modal', async () => {
    const user = userEvent.setup();
    renderModal({ footer: <button type="button">Save</button> });
    await user.tab();
    await user.tab();
    expect(screen.getByRole('button', { name: 'Save' })).toHaveFocus();
    await user.tab();
    expect(screen.getByLabelText('first')).toHaveFocus();
    await user.tab({ shift: true });
    expect(screen.getByRole('button', { name: 'Save' })).toHaveFocus();
  });

  it('closes on Escape', async () => {
    const user = userEvent.setup();
    const onClose = renderModal();
    await user.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('stays open on Escape when dismissOnEscape is false', async () => {
    const user = userEvent.setup();
    const onClose = renderModal({ dismissOnEscape: false });
    await user.keyboard('{Escape}');
    expect(onClose).not.toHaveBeenCalled();
    expect(screen.getByRole('dialog')).toBeInTheDocument();
  });

  it('closes on backdrop click by default but not when dismissal is off', async () => {
    const user = userEvent.setup();
    const onClose = renderModal();
    await user.click(screen.getByTestId('modal-backdrop'));
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('stays open on backdrop click when dismissOnBackdrop is false', async () => {
    const user = userEvent.setup();
    const onClose = renderModal({ dismissOnBackdrop: false });
    await user.click(screen.getByTestId('modal-backdrop'));
    expect(onClose).not.toHaveBeenCalled();
  });

  it('does not close when clicking inside the dialog', async () => {
    const user = userEvent.setup();
    const onClose = renderModal();
    await user.click(screen.getByRole('dialog'));
    expect(onClose).not.toHaveBeenCalled();
  });

  it('returns focus to the opener on close', async () => {
    const user = userEvent.setup();
    const Harness = () => {
      const [open, setOpen] = useState(false);
      return (
        <ThemeProvider theme={theme}>
          <button type="button" onClick={() => setOpen(true)}>
            Open
          </button>
          <Modal open={open} title="T" onClose={() => setOpen(false)}>
            <button type="button">Inside</button>
          </Modal>
        </ThemeProvider>
      );
    };
    render(<Harness />);
    const opener = screen.getByRole('button', { name: 'Open' });
    await user.click(opener);
    expect(screen.getByRole('button', { name: 'Inside' })).toHaveFocus();
    await user.keyboard('{Escape}');
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(opener).toHaveFocus();
  });
});
