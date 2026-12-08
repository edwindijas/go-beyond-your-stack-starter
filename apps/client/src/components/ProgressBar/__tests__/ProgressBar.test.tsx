import { render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { theme } from '@/theme';
import { ProgressBar } from '../ProgressBar';

const renderBar = (percent: number) =>
  render(
    <ThemeProvider theme={theme}>
      <ProgressBar percent={percent} label="Go progress" />
    </ThemeProvider>,
  );

describe('ProgressBar', () => {
  it('exposes the value to assistive technology', () => {
    renderBar(42.4);
    const bar = screen.getByRole('progressbar', { name: 'Go progress' });
    expect(bar).toHaveAttribute('aria-valuenow', '42');
    expect(bar).toHaveAttribute('aria-valuemin', '0');
    expect(bar).toHaveAttribute('aria-valuemax', '100');
  });

  it.each([
    [-10, '0'],
    [250, '100'],
    [Number.NaN, '0'],
  ])('clamps %s to %s', (input, expected) => {
    renderBar(input);
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', expected);
  });
});
