import { render } from '@testing-library/react';
import type { ReactElement } from 'react';
import { createMemoryRouter, RouterProvider, useLocation } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { theme } from '@/theme';

const Where = () => <p data-testid="location">{useLocation().pathname}</p>;

/** Renders `ui` at `/` in a memory router that shows where navigation ended up. */
export const renderAtRoot = (ui: ReactElement) => {
  const router = createMemoryRouter(
    [
      {
        path: '*',
        element: (
          <>
            {ui}
            <Where />
          </>
        ),
      },
    ],
    { initialEntries: ['/'] },
  );
  return render(
    <ThemeProvider theme={theme}>
      <RouterProvider router={router} />
    </ThemeProvider>,
  );
};
