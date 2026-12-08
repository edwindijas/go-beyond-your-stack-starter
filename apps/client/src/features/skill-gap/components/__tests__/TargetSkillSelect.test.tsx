import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { skillGapApi } from '../../api/skillGapApi';
import { TargetSkillSelect } from '../TargetSkillSelect';

const renderSelect = (onChange = vi.fn(), value?: number) => {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <ThemeProvider theme={theme}>
        <TargetSkillSelect value={value} onChange={onChange} />
      </ThemeProvider>
    </QueryClientProvider>,
  );
  return onChange;
};

afterEach(() => vi.restoreAllMocks());

describe('TargetSkillSelect', () => {
  it('lists skills and reports the selected id', async () => {
    vi.spyOn(skillGapApi, 'listTargetSkills').mockResolvedValue([
      { id: 1, name: 'Go', type: 'language' },
      { id: 2, name: 'Python', type: 'language' },
    ]);
    const onChange = renderSelect();
    const select = await screen.findByLabelText('Target skill');
    await screen.findByRole('option', { name: 'Python' });
    await userEvent.selectOptions(select, 'Python');
    expect(onChange).toHaveBeenCalledWith(2);
  });

  it('reflects the current value', async () => {
    vi.spyOn(skillGapApi, 'listTargetSkills').mockResolvedValue([
      { id: 1, name: 'Go', type: 'language' },
    ]);
    renderSelect(vi.fn(), 1);
    await screen.findByRole('option', { name: 'Go' });
    expect(screen.getByLabelText('Target skill')).toHaveValue('1');
  });

  it('is disabled while loading', () => {
    vi.spyOn(skillGapApi, 'listTargetSkills').mockReturnValue(new Promise(() => {}));
    renderSelect();
    expect(screen.getByLabelText('Target skill')).toBeDisabled();
  });

  it('shows an error when the list fails', async () => {
    vi.spyOn(skillGapApi, 'listTargetSkills').mockRejectedValue(new Error('boom'));
    renderSelect();
    expect(await screen.findByRole('alert')).toHaveTextContent(/could not load skills/i);
  });
});
