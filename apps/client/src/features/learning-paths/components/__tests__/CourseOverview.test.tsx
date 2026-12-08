import { render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { CourseOverview } from '../CourseOverview';

describe('CourseOverview', () => {
  it('shows description, difficulty and scope', () => {
    render(
      <ThemeProvider theme={theme}>
        <CourseOverview
          targetSkill="Go"
          course={{
            name: 'Learn Go',
            description: 'About this path',
            language: 'go',
            difficulty: 'advanced',
            scope: { tasks: 4, concepts: 3, estimated_minutes: 90 },
          }}
        />
      </ThemeProvider>,
    );
    expect(screen.getByText('About this path')).toBeInTheDocument();
    expect(screen.getByText('Go')).toBeInTheDocument();
    expect(screen.getByText('advanced')).toBeInTheDocument();
    expect(screen.getByText('4 tasks, 3 concepts')).toBeInTheDocument();
    expect(screen.getByText('90 min')).toBeInTheDocument();
  });
});
