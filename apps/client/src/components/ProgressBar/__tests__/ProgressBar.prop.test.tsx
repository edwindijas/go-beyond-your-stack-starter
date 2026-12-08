import { render, screen, cleanup } from '@testing-library/react';
import fc from 'fast-check';
import { ThemeProvider } from 'styled-components';
import { theme } from '@/theme';
import { ProgressBar } from '../ProgressBar';

describe('ProgressBar properties', () => {
  it('always reports a value between 0 and 100', () => {
    fc.assert(
      fc.property(fc.double({ noNaN: false }), (percent) => {
        render(
          <ThemeProvider theme={theme}>
            <ProgressBar percent={percent} label="p" />
          </ThemeProvider>,
        );
        const now = Number(screen.getByRole('progressbar').getAttribute('aria-valuenow'));
        cleanup();
        return now >= 0 && now <= 100;
      }),
    );
  });
});
