import { render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { theme } from '@/theme';
import { Card } from './Card';

describe('Card', () => {
  it('renders children on the surface color with a border', () => {
    render(
      <ThemeProvider theme={theme}>
        <Card data-testid="card">content</Card>
      </ThemeProvider>,
    );
    const card = screen.getByTestId('card');
    expect(card).toHaveTextContent('content');
    expect(card).toHaveStyle({ background: theme.colors.surface });
    expect(card).toHaveStyle({ borderColor: theme.colors.border });
  });
});
