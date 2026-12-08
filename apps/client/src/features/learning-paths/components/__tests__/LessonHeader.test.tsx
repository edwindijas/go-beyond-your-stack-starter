import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { LessonHeader, type LessonHeaderProps } from '../LessonHeader';

const props: LessonHeaderProps = {
  userPathId: 3,
  pathName: 'Learn Go',
  conceptName: 'Memory Management',
  conceptDescription: 'About memory.',
  level: 'advanced',
  estimatedMinutes: 35,
  completed: false,
};

const renderHeader = (over: Partial<LessonHeaderProps> = {}) =>
  render(
    <ThemeProvider theme={theme}>
      <MemoryRouter>
        <LessonHeader {...props} {...over} />
      </MemoryRouter>
    </ThemeProvider>,
  );

describe('LessonHeader', () => {
  it('links back to the path overview', () => {
    renderHeader();
    expect(screen.getByRole('link', { name: 'Back to Learning Path' })).toHaveAttribute(
      'href',
      '/learning-path/user/3',
    );
  });

  it('shows breadcrumb, name, description, level and minutes', () => {
    renderHeader();
    const crumbs = screen.getByRole('navigation', { name: 'Breadcrumb' });
    expect(crumbs).toHaveTextContent('Learning Path');
    expect(crumbs).toHaveTextContent('Learn Go');
    expect(crumbs).toHaveTextContent('Memory Management');
    expect(
      screen.getByRole('heading', { level: 1, name: 'Memory Management' }),
    ).toBeInTheDocument();
    expect(screen.getByText('About memory.')).toBeInTheDocument();
    expect(screen.getByText('Level: advanced')).toBeInTheDocument();
    expect(screen.getByText('35 min')).toBeInTheDocument();
  });

  it('shows the completed indicator only when completed', () => {
    const { unmount } = renderHeader();
    expect(screen.queryByText('Completed')).not.toBeInTheDocument();
    unmount();
    renderHeader({ completed: true });
    expect(screen.getByText('Completed')).toBeInTheDocument();
  });

  it('has no mark-completed control or percentage', () => {
    renderHeader({ completed: true });
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
    expect(screen.queryByText(/%/)).not.toBeInTheDocument();
  });
});
