import { render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { theme } from '@/theme';
import { Text } from './Text';

function renderText(ui: React.ReactElement) {
  return render(<ThemeProvider theme={theme}>{ui}</ThemeProvider>);
}

describe('Text', () => {
  it('uses the body variant by default', () => {
    renderText(<Text>hello</Text>);
    expect(screen.getByText('hello')).toHaveStyle({ color: theme.colors.text, fontSize: '16px' });
  });

  it('renders the muted variant', () => {
    renderText(<Text variant="muted">quiet</Text>);
    expect(screen.getByText('quiet')).toHaveStyle({ color: theme.colors.mutedText });
  });

  it('renders the heading variant as another element', () => {
    renderText(
      <Text variant="heading" as="h1">
        title
      </Text>,
    );
    expect(screen.getByRole('heading', { name: 'title' })).toHaveStyle({ fontWeight: '600' });
  });
});
