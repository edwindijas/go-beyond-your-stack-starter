import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { LockedNotice } from '../LockedNotice';

const LocationDisplay = () => <p data-testid="location">{useLocation().pathname}</p>;

const renderNotice = (name?: string) =>
  render(
    <ThemeProvider theme={theme}>
      <MemoryRouter initialEntries={['/locked']}>
        <Routes>
          <Route
            path="/locked"
            element={<LockedNotice userPathId={3} currentTaskId={12} currentTaskName={name} />}
          />
          <Route path="*" element={<LocationDisplay />} />
        </Routes>
      </MemoryRouter>
    </ThemeProvider>,
  );

describe('LockedNotice', () => {
  it('names the outstanding task as the one to complete first', () => {
    renderNotice('Practise: Stacks');
    expect(screen.getByText(/Complete "Practise: Stacks" first/)).toBeInTheDocument();
  });

  it('falls back to a generic phrase without a name', () => {
    renderNotice();
    expect(screen.getByText(/Complete your current task first/)).toBeInTheDocument();
  });

  it('navigates to the current task', async () => {
    renderNotice();
    await userEvent.click(screen.getByRole('button', { name: 'Go to Current Task' }));
    expect(screen.getByTestId('location')).toHaveTextContent('/learning-path/user/3/task/12');
  });
});
