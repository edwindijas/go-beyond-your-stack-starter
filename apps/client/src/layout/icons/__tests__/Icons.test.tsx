import { render } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { ThemeProvider } from 'styled-components';
import { theme } from '@/theme';
import {
  AssessmentsIcon,
  ChevronIcon,
  MenuIcon,
  CheckIcon,
  EyeIcon,
  EyeOffIcon,
  LockIcon,
  PencilIcon,
  PlusIcon,
  SearchIcon,
  UserIcon,
  OverviewIcon,
  PathsIcon,
  ProgressIcon,
  SkillsIcon,
} from '..';

const icons = {
  OverviewIcon,
  SkillsIcon,
  PathsIcon,
  AssessmentsIcon,
  ProgressIcon,
  ChevronIcon,
  MenuIcon,
  CheckIcon,
  EyeIcon,
  EyeOffIcon,
  LockIcon,
  PencilIcon,
  PlusIcon,
  SearchIcon,
  UserIcon,
};

describe('icons', () => {
  it.each(Object.entries(icons))('%s is a decorative svg with a shared viewBox', (_name, Icon) => {
    const { container } = render(
      <ThemeProvider theme={theme}>
        <Icon />
      </ThemeProvider>,
    );
    const svg = container.querySelector('svg');
    expect(svg).not.toBeNull();
    expect(svg?.getAttribute('aria-hidden')).toBe('true');
    expect(svg?.getAttribute('viewBox')).toBe('0 0 24 24');
    expect(svg?.querySelector('path, rect, circle')).not.toBeNull();
  });
});
