import { render, screen, within } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import type { GapConcept, Overview } from '../../schemas/overviewSchemas';
import { SkillGapOverview } from '../SkillGapOverview';

const concept = (id: number, level: GapConcept['level'], addressed: boolean): GapConcept => ({
  id,
  name: `Concept ${id}`,
  description: `Desc ${id}`,
  level,
  category: 'general',
  learning_status: 'new',
  learning_action: 'learn',
  explanation: '',
  addressed,
});

const gap: Overview['gap'] = {
  empty: false,
  existing_skills: [{ name: 'JavaScript', level: 'advanced' }],
  target_skill: { id: 1, name: 'Go' },
  current_level: 'basic',
  target_level: 'advanced',
  groups: {
    basic: [concept(1, 'basic', true)],
    intermediate: [],
    advanced: [concept(4, 'advanced', false)],
  },
  known: [concept(5, 'basic', false)],
  how_addressed: 'Covers 1 of 2 concepts.',
};

const renderGap = (g: Overview['gap']) =>
  render(
    <ThemeProvider theme={theme}>
      <SkillGapOverview gap={g} />
    </ThemeProvider>,
  );

describe('SkillGapOverview', () => {
  it('shows existing skills, target skill and levels', () => {
    renderGap(gap);
    expect(screen.getByText('JavaScript (advanced)')).toBeInTheDocument();
    expect(screen.getByText('Go')).toBeInTheDocument();
    expect(screen.getByText('Current level: basic')).toBeInTheDocument();
    expect(screen.getByText('Target level: advanced')).toBeInTheDocument();
  });

  it('groups concepts and shows the addressed indicator', () => {
    renderGap(gap);
    const foundational = screen.getByRole('region', { name: 'Foundational' });
    expect(within(foundational).getByText('Addressed by this path')).toBeInTheDocument();
    const advanced = screen.getByRole('region', { name: 'Advanced' });
    expect(within(advanced).getByText('Not addressed')).toBeInTheDocument();
    expect(screen.queryByRole('region', { name: 'Intermediate' })).not.toBeInTheDocument();
  });

  it('shows known concepts and the how_addressed text', () => {
    renderGap(gap);
    const known = screen.getByRole('region', { name: 'Already known' });
    expect(within(known).getByText('Concept 5')).toBeInTheDocument();
    expect(within(known).queryByText('Not addressed')).not.toBeInTheDocument();
    expect(screen.getByText('Covers 1 of 2 concepts.')).toBeInTheDocument();
  });

  it('shows the empty state when the gap is empty', () => {
    renderGap({
      ...gap,
      empty: true,
      groups: { basic: [], intermediate: [], advanced: [] },
      known: [],
      how_addressed: '',
    });
    expect(screen.getByText('No concepts were identified for this skill gap.')).toBeInTheDocument();
    expect(screen.queryByRole('region', { name: 'Foundational' })).not.toBeInTheDocument();
  });
});
