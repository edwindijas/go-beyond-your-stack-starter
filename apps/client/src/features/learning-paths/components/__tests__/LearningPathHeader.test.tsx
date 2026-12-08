import { render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { LearningPathHeader } from '../LearningPathHeader';

const course = {
  name: 'Learn Go',
  description: 'd',
  language: 'go',
  difficulty: 'basic',
  scope: { tasks: 1, concepts: 1, estimated_minutes: 10 },
};

describe('LearningPathHeader', () => {
  it('shows the path name and target skill', () => {
    render(
      <ThemeProvider theme={theme}>
        <LearningPathHeader course={course} targetSkill="Go" />
      </ThemeProvider>,
    );
    expect(screen.getByRole('heading', { level: 1, name: 'Learn Go' })).toBeInTheDocument();
    expect(screen.getByText(/Target skill: Go/)).toBeInTheDocument();
  });
});
