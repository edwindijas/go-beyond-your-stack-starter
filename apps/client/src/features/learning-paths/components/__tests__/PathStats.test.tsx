import { render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { overviewFixture } from '../../schemas/__tests__/testdata/overviewFixtures';
import { PathStats } from '../PathStats';

const wrap = (ui: React.ReactElement) => render(<ThemeProvider theme={theme}>{ui}</ThemeProvider>);

describe('PathStats', () => {
  it('shows the generated tasks and the personalised time of a started path', () => {
    wrap(<PathStats overview={overviewFixture} />);
    expect(screen.getByText('Learning tasks').nextSibling).toHaveTextContent('4');
    expect(screen.getByText('Estimated time').nextSibling).toHaveTextContent('2 h');
    expect(screen.getByText('Shortened from 2 h 30 min')).toBeInTheDocument();
    expect(screen.getByText('Skills to adapt').nextSibling).toHaveTextContent('1');
    expect(screen.getByText('New skills').nextSibling).toHaveTextContent('1');
  });

  it('shows only analysis counts in a preview', () => {
    wrap(<PathStats overview={{ ...overviewFixture, path: null }} />);
    expect(screen.queryByText('Learning tasks')).not.toBeInTheDocument();
    expect(screen.queryByText('Estimated time')).not.toBeInTheDocument();
    expect(screen.getByText(/created from this analysis when you start/)).toBeInTheDocument();
  });
});
