import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { overviewFixture } from '../../schemas/__tests__/testdata/overviewFixtures';
import type { AnalysisItem, SkillAnalysis as Data } from '../../schemas/overviewSchemas';
import { SkillAnalysis } from '../SkillAnalysis';

const wrap = (ui: React.ReactElement) => render(<ThemeProvider theme={theme}>{ui}</ThemeProvider>);
const base = overviewFixture.analysis;

const item = (id: number, over: Partial<AnalysisItem> = {}): AnalysisItem => ({
  ...base.new[0]!,
  id,
  name: `Concept ${id}`,
  ...over,
});

describe('SkillAnalysis', () => {
  it('shows the title, subtitle and the three counts', () => {
    wrap(<SkillAnalysis analysis={base} started />);
    expect(screen.getByRole('heading', { name: 'Your Skill Analysis' })).toBeInTheDocument();
    expect(screen.getByText(/See how your existing knowledge compares/)).toBeInTheDocument();
    const summary = screen.getByRole('list', { name: 'Analysis summary' });
    expect(within(summary).getByText('Skills already covered').previousSibling).toHaveTextContent(
      '1',
    );
    expect(within(summary).getByText('Skills requiring adaptation')).toBeInTheDocument();
    expect(within(summary).getByText('New skills to learn')).toBeInTheDocument();
  });

  it('opens small categories and expands a concept to its details', async () => {
    wrap(<SkillAnalysis analysis={base} started />);
    await userEvent.click(screen.getByRole('button', { name: /Structs/ }));
    expect(screen.getByText('You know Python classes. Learn how Go does it.')).toBeInTheDocument();
    expect(screen.getByText('70%')).toBeInTheDocument();
    expect(screen.getByText('30 min (was 1 h)')).toBeInTheDocument();
    expect(screen.getByText('Learning tasks').nextSibling).toHaveTextContent('2');
  });

  it('hides task counts and durations in a preview', async () => {
    wrap(<SkillAnalysis analysis={base} started={false} />);
    await userEvent.click(screen.getByRole('button', { name: /Structs/ }));
    expect(screen.queryByText('Learning tasks')).not.toBeInTheDocument();
  });

  it('keeps covered concepts free of task details', async () => {
    wrap(<SkillAnalysis analysis={base} started />);
    await userEvent.click(screen.getByRole('button', { name: /Variables/ }));
    expect(screen.getByText('Required proficiency')).toBeInTheDocument();
    expect(screen.queryByText('Learning tasks')).not.toBeInTheDocument();
  });

  it('starts a long category closed and lists it ten at a time', async () => {
    const many = Array.from({ length: 25 }, (_, i) => item(100 + i));
    const analysis: Data = { ...base, new: many, summary: { ...base.summary, new: 25 } };
    wrap(<SkillAnalysis analysis={analysis} started />);
    expect(screen.queryByText('Concept 100')).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: /New skills to learn/ }));
    expect(screen.getByText('Concept 109')).toBeInTheDocument();
    expect(screen.queryByText('Concept 110')).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Show more (15 left)' }));
    expect(screen.getByText('Concept 119')).toBeInTheDocument();
  });

  it('shows an empty state for a category without concepts', async () => {
    const analysis: Data = { ...base, covered: [], summary: { ...base.summary, covered: 0 } };
    wrap(<SkillAnalysis analysis={analysis} started />);
    await userEvent.click(screen.getByRole('button', { name: /Already covered/ }));
    expect(screen.getByText(/None of this path's skills are covered/)).toBeInTheDocument();
  });

  it('says that nothing is left to learn when every skill is covered', () => {
    const analysis: Data = {
      ...base,
      adapt: [],
      new: [],
      summary: { covered: 1, adapt: 0, new: 0, total: 1 },
      complete: true,
    };
    wrap(<SkillAnalysis analysis={analysis} started={false} />);
    expect(screen.getByRole('status')).toHaveTextContent('No learning tasks are required');
  });
});
