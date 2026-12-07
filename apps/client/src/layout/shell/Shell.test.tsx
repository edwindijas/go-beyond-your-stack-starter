import { render, screen } from '@testing-library/react';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { theme } from '@/theme';
import { Shell } from './Shell';

describe('Shell', () => {
  it('renders the header and the matched child route', () => {
    const router = createMemoryRouter([
      { path: '/', Component: Shell, children: [{ index: true, element: <p>child page</p> }] },
    ]);
    render(
      <ThemeProvider theme={theme}>
        <RouterProvider router={router} />
      </ThemeProvider>,
    );
    expect(screen.getByRole('banner')).toHaveTextContent('Go beyond your stack');
    expect(screen.getByRole('main')).toHaveTextContent('child page');
  });
});
