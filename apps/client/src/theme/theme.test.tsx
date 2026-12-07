import { render, screen } from '@testing-library/react';
import styled, { ThemeProvider } from 'styled-components';
import { theme } from '@/theme';

const StyledProbe = styled.p`
  color: ${({ theme }) => theme.colors.mutedText};
`;

describe('theme', () => {
  it('exposes the monochrome tokens', () => {
    expect(theme.colors).toEqual({
      background: '#ffffff',
      surface: '#f5f5f5',
      border: '#e5e5e5',
      mutedText: '#737373',
      text: '#0a0a0a',
      inverse: '#000000',
      danger: '#b91c1c',
      success: '#15803d',
      overlay: 'rgba(0, 0, 0, 0.5)',
    });
    expect(theme.spacing.xs).toBe('4px');
  });

  it('is passed to styled components by the provider', () => {
    render(
      <ThemeProvider theme={theme}>
        <StyledProbe>probe</StyledProbe>
      </ThemeProvider>,
    );
    expect(screen.getByText('probe')).toHaveStyle({ color: '#737373' });
  });
});
