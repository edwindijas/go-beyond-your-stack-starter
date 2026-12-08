import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { LanguageSelector } from '../LanguageSelector';

const setup = (languages: string[], onChange = vi.fn()) => {
  render(
    <ThemeProvider theme={theme}>
      <LanguageSelector languages={languages} value={languages[0] ?? ''} onChange={onChange} />
    </ThemeProvider>,
  );
  return onChange;
};

describe('LanguageSelector', () => {
  it('lists exactly the given languages in order with display names', () => {
    setup(['go', 'cpp', 'python']);
    const options = screen.getAllByRole('option').map((o) => o.textContent);
    expect(options).toEqual(['Go', 'C++', 'Python']);
  });

  it('is labelled and reports the picked language', async () => {
    const onChange = setup(['go', 'java']);
    await userEvent.selectOptions(screen.getByLabelText('Language'), 'java');
    expect(onChange).toHaveBeenCalledWith('java');
  });
});
