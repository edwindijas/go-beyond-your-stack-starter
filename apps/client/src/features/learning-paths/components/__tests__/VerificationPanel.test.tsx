import { render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import type { VerificationResult } from '../../schemas/taskSchemas';
import { VerificationPanel, type VerificationPanelProps } from '../VerificationPanel';

const renderPanel = (props: VerificationPanelProps) =>
  render(
    <ThemeProvider theme={theme}>
      <VerificationPanel {...props} />
    </ThemeProvider>,
  );

const result: VerificationResult = {
  status: 'verified',
  outcome_achieved: true,
  feedback: 'Well done',
  strengths: ['Readable'],
  improvements: [],
  suggestions: ['Add tests'],
  recommendations: [],
};

describe('VerificationPanel', () => {
  it('shows nothing without a submission', () => {
    const { container } = renderPanel({});
    expect(container).toBeEmptyDOMElement();
  });

  it('shows the not reviewed state for a pending submission', () => {
    renderPanel({ hasPendingSubmission: true });
    expect(screen.getByText('Not reviewed yet')).toBeInTheDocument();
  });

  it('shows status, outcome, feedback and non-empty lists only', () => {
    renderPanel({ result });
    expect(screen.getByText('Status: Verified')).toBeInTheDocument();
    expect(screen.getByText('Outcome achieved: Yes')).toBeInTheDocument();
    expect(screen.getByText('Well done')).toBeInTheDocument();
    expect(screen.getByText('Readable')).toBeInTheDocument();
    expect(screen.getByText('Add tests')).toBeInTheDocument();
    expect(screen.queryByText('Improvements')).not.toBeInTheDocument();
    expect(screen.queryByText('Recommendations')).not.toBeInTheDocument();
  });

  it('renders HTML in the text as plain text', () => {
    const { container } = renderPanel({ result: { ...result, feedback: '<b>bold</b>' } });
    expect(screen.getByText('<b>bold</b>')).toBeInTheDocument();
    expect(container.querySelector('b')).toBeNull();
  });
});
