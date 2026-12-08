import { render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { TaskBrief } from '../TaskBrief';
import type { TaskDefinition } from '../../schemas/taskSchemas';

const definition: TaskDefinition = {
  title: 'Counter factory',
  type: 'code',
  difficulty: 'basic',
  estimated_minutes: 15,
  description: 'Write a function that returns a counter.',
  question: 'How do you build a counter?',
  expected_outcome: 'Each counter keeps its own count.',
  hints: [],
  tags: ['scope'],
  languages: ['go'],
  reference_language: 'go',
  has_choice_question: false,
};

const renderBrief = (def: TaskDefinition | null) =>
  render(
    <ThemeProvider theme={theme}>
      <TaskBrief definition={def} conceptName="Closures" conceptDescription="Concept text." />
    </ThemeProvider>,
  );

describe('TaskBrief', () => {
  it('shows the intro and the challenge sections', () => {
    renderBrief(definition);
    expect(screen.getByRole('region', { name: 'About this task' })).toHaveTextContent(
      'This basic task practises Closures.',
    );
    const challenge = screen.getByRole('region', { name: 'Your Challenge' });
    expect(challenge).toHaveTextContent('Counter factory');
    expect(challenge).toHaveTextContent('How do you build a counter?');
    expect(challenge).toHaveTextContent('Each counter keeps its own count.');
    expect(challenge).toHaveTextContent('Write a function that returns a counter.');
  });

  it('shows the concept description when there is no definition', () => {
    renderBrief(null);
    expect(screen.getByText('Concept text.')).toBeInTheDocument();
    expect(screen.queryByText('Your Challenge')).not.toBeInTheDocument();
  });

  it('renders markup as plain text', () => {
    renderBrief({ ...definition, question: '<b>bold</b>' });
    expect(screen.getByText('<b>bold</b>')).toBeInTheDocument();
  });
});
