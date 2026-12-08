import { render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import type { GapConcept, LearningStatus } from '../../schemas/skillGapSchemas';
import { ConceptItem } from '../ConceptItem';
import { StatusBadge } from '../StatusBadge';

const wrap = (ui: React.ReactElement) =>
  render(
    <ThemeProvider theme={theme}>
      <ul>{ui}</ul>
    </ThemeProvider>,
  );

const concept: GapConcept = {
  id: 1,
  name: 'Closures',
  description: 'Functions capturing scope',
  level: 'basic',
  category: 'functions',
  parent_id: 2,
  learning_status: 'adapt_and_fill_gaps',
  explanation: 'Similar to what you know.',
  source: {
    skill: { id: 9, name: 'Python', level: 'advanced' },
    similarity: 0.756,
    source_construct: null,
    target_construct: null,
  },
};

describe('StatusBadge', () => {
  it.each<[LearningStatus, string, string]>([
    ['new', 'New', '+'],
    ['adapt_and_fill_gaps', 'Adapt and fill gaps', '↻'],
    ['ignore', 'Applicable knowledge', '✓'],
  ])('%s shows label and glyph', (status, label, glyph) => {
    const { container } = wrap(<StatusBadge status={status} />);
    expect(screen.getByText(label)).toBeInTheDocument();
    expect(container.querySelector('[aria-hidden="true"]')?.textContent).toBe(glyph);
  });

  it('uses a distinct label and glyph per status', () => {
    const texts = (['new', 'adapt_and_fill_gaps', 'ignore'] as const).map((s) => {
      const { container, unmount } = wrap(<StatusBadge status={s} />);
      const text = container.textContent;
      unmount();
      return text;
    });
    expect(new Set(texts).size).toBe(3);
  });
});

describe('ConceptItem', () => {
  it('shows name, description, badge, explanation, source and parent', () => {
    wrap(<ConceptItem concept={concept} parentName="Functions" />);
    expect(screen.getByText('Closures')).toBeInTheDocument();
    expect(screen.getByText('Functions capturing scope')).toBeInTheDocument();
    expect(screen.getByText('Adapt and fill gaps')).toBeInTheDocument();
    expect(screen.getByText('Similar to what you know.')).toBeInTheDocument();
    expect(screen.getByText(/Python.*76% similar/)).toBeInTheDocument();
    expect(screen.getByText('Parent: Functions')).toBeInTheDocument();
  });

  it('omits source and parent when absent', () => {
    wrap(<ConceptItem concept={{ ...concept, source: null, parent_id: null }} />);
    expect(screen.queryByText(/Source skill/)).not.toBeInTheDocument();
    expect(screen.queryByText(/Parent:/)).not.toBeInTheDocument();
  });

  it('omits the percentage when similarity is null', () => {
    wrap(
      <ConceptItem concept={{ ...concept, source: { ...concept.source!, similarity: null } }} />,
    );
    expect(screen.getByText('Source skill: Python')).toBeInTheDocument();
  });
});
