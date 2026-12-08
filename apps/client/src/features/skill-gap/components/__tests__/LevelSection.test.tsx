import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';

import { theme } from '@/theme';

import type { GapConcept } from '../../schemas/skillGapSchemas';
import { LevelSection } from '../LevelSection';

const makeConcept = (id: number, name: string, parent_id: number | null = null): GapConcept => ({
  id,
  name,
  description: `${name} description`,
  level: 'basic',
  category: 'general',
  parent_id,
  learning_status: 'new',
  explanation: `${name} explanation`,
  source: null,
});

const counts = { total: 2, new: 1, adapt_and_fill_gaps: 1, ignore: 0 };
const concepts = [makeConcept(1, 'Variables'), makeConcept(2, 'Closures', 1)];
const parentNames = new Map([[1, 'Variables']]);

const renderSections = (initial: [boolean, boolean] = [false, false]) =>
  render(
    <ThemeProvider theme={theme}>
      <LevelSection
        title="Basic"
        counts={counts}
        concepts={concepts}
        parentNames={parentNames}
        initialExpanded={initial[0]}
      />
      <LevelSection
        title="Advanced"
        counts={{ total: 5, new: 2, adapt_and_fill_gaps: 3, ignore: 0 }}
        concepts={[makeConcept(9, 'Generics')]}
        parentNames={parentNames}
        initialExpanded={initial[1]}
      />
    </ThemeProvider>,
  );

describe('LevelSection', () => {
  it('shows the four counts in the header', () => {
    renderSections();
    const header = screen.getByRole('button', { name: /^Basic/ });
    expect(header).toHaveTextContent('Total: 2');
    expect(header).toHaveTextContent('New: 1');
    expect(header).toHaveTextContent('Adapt and fill gaps: 1');
    expect(header).toHaveTextContent('Ignore: 0');
  });

  it('renders no items while collapsed', () => {
    renderSections();
    const header = screen.getByRole('button', { name: /^Basic/ });
    expect(header).toHaveAttribute('aria-expanded', 'false');
    expect(screen.queryByText('Variables')).not.toBeInTheDocument();
    expect(screen.queryByRole('listitem')).not.toBeInTheDocument();
  });

  it('toggles open and closed and links the header to the region', async () => {
    const user = userEvent.setup();
    renderSections();
    const header = screen.getByRole('button', { name: /^Basic/ });

    await user.click(header);
    expect(header).toHaveAttribute('aria-expanded', 'true');
    expect(header.getAttribute('aria-controls')).toBeTruthy();
    expect(document.getElementById(header.getAttribute('aria-controls') as string)).not.toBeNull();
    expect(screen.getAllByRole('listitem')).toHaveLength(2);
    expect(screen.getByText('Parent: Variables')).toBeInTheDocument();

    await user.click(header);
    expect(header).toHaveAttribute('aria-expanded', 'false');
    expect(screen.queryByRole('listitem')).not.toBeInTheDocument();
  });

  it('keeps sections independent', async () => {
    const user = userEvent.setup();
    renderSections();
    const basic = screen.getByRole('button', { name: /^Basic/ });
    const advanced = screen.getByRole('button', { name: /^Advanced/ });

    await user.click(basic);
    expect(basic).toHaveAttribute('aria-expanded', 'true');
    expect(advanced).toHaveAttribute('aria-expanded', 'false');
    expect(screen.queryByText('Generics')).not.toBeInTheDocument();

    await user.click(advanced);
    await user.click(basic);
    expect(basic).toHaveAttribute('aria-expanded', 'false');
    expect(advanced).toHaveAttribute('aria-expanded', 'true');
    expect(screen.getByText('Generics')).toBeInTheDocument();
  });

  it('honours initialExpanded', () => {
    renderSections([true, false]);
    expect(screen.getByRole('button', { name: /^Basic/ })).toHaveAttribute('aria-expanded', 'true');
    expect(screen.getByText('Closures')).toBeInTheDocument();
  });
});
