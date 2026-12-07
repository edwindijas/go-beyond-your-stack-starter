import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import fc from 'fast-check';
import { useState } from 'react';
import { ThemeProvider } from 'styled-components';
import { afterEach, describe, it, expect } from 'vitest';

import { theme } from '@/theme';
import { EditProfileModal } from '../EditProfileModal';

// Feature: profile-and-skills-management, Property 14: Edit profile modal prefill and cancel
// **Validates: Requirements 11.1, 11.9, 11.10**

// Text inputs strip line breaks, so keep generated values free of them.
const text = fc.string({ maxLength: 30 }).filter((s) => !/[\r\n]/.test(s));

const profileArb = fc.record({
  first_name: text,
  last_name: text,
  email: fc.constant('user@example.com'),
  username: fc.option(text, { nil: null }),
});

type ProfileValue = {
  first_name: string;
  last_name: string;
  email: string;
  username: string | null;
};

const Harness = ({ profile }: { profile: ProfileValue }) => {
  const [open, setOpen] = useState(true);
  return (
    <>
      <button type="button" onClick={() => setOpen(true)}>
        reopen
      </button>
      <EditProfileModal
        open={open}
        profile={profile}
        onClose={() => setOpen(false)}
        onSuccess={() => undefined}
      />
    </>
  );
};

const labels = ['First name', 'Last name', 'Username'] as const;

const currentValues = () =>
  labels.map((label) => (screen.getByLabelText(label) as HTMLInputElement).value);

afterEach(cleanup);

describe('EditProfileModal property: prefill and cancel', () => {
  it('opens with saved values and discards typed text after Cancel', () => {
    fc.assert(
      fc.property(profileArb, fc.tuple(text, text, text), (profile, typed) => {
        const client = new QueryClient();
        render(
          <QueryClientProvider client={client}>
            <ThemeProvider theme={theme}>
              <Harness profile={profile} />
            </ThemeProvider>
          </QueryClientProvider>,
        );
        const saved = [profile.first_name, profile.last_name, profile.username ?? ''];

        expect(currentValues()).toEqual(saved);

        labels.forEach((label, i) => {
          fireEvent.change(screen.getByLabelText(label), { target: { value: typed[i] } });
        });
        expect(currentValues()).toEqual(typed);

        fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
        expect(screen.queryByRole('dialog')).not.toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'reopen' }));
        expect(currentValues()).toEqual(saved);

        cleanup();
      }),
      { numRuns: 100 },
    );
  });
});
