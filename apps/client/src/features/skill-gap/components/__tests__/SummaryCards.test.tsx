import { render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import type { GapAnalysis } from '../../schemas/skillGapSchemas';
import { SummaryCards } from '../SummaryCards';

const counts = (total: number, n: number, a: number, i: number) => ({
  total,
  new: n,
  adapt_and_fill_gaps: a,
  ignore: i,
});

// Deliberately inconsistent with the sums, to prove nothing is recounted.
const summary: GapAnalysis['summary'] = counts(99, 11, 22, 33);
const levels: GapAnalysis['levels'] = {
  basic: counts(0, 4, 0, 0),
  intermediate: counts(0, 5, 0, 0),
  advanced: counts(0, 6, 0, 0),
};

describe('SummaryCards', () => {
  it('shows the response counts as given', () => {
    render(
      <ThemeProvider theme={theme}>
        <SummaryCards summary={summary} levels={levels} />
      </ThemeProvider>,
    );
    expect(screen.getByTestId('summary-total')).toHaveTextContent('Total concepts99');
    expect(screen.getByTestId('summary-new')).toHaveTextContent('New11');
    expect(screen.getByTestId('summary-adapt')).toHaveTextContent('22');
    expect(screen.getByTestId('summary-ignore')).toHaveTextContent('33');
    expect(screen.getByTestId('summary-level-basic')).toHaveTextContent('Basic4');
    expect(screen.getByTestId('summary-level-intermediate')).toHaveTextContent('Intermediate5');
    expect(screen.getByTestId('summary-level-advanced')).toHaveTextContent('Advanced6');
  });
});
