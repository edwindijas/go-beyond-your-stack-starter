import { render, screen } from '@testing-library/react';
import type { ComponentType } from 'react';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { EditProfilePage } from '../EditProfilePage';
import { EditSkillsPage } from '../EditSkillsPage';
import { AccountSettingsPage } from '../AccountSettingsPage';

const cases: ReadonlyArray<[string, ComponentType, string]> = [
  ['EditProfilePage', EditProfilePage, 'Edit Profile'],
  ['EditSkillsPage', EditSkillsPage, 'Edit Skills'],
  ['AccountSettingsPage', AccountSettingsPage, 'Account Settings'],
];

describe.each(cases)('%s', (_name, Page, title) => {
  it('renders the h1 title and Hello World!', () => {
    render(
      <ThemeProvider theme={theme}>
        <Page />
      </ThemeProvider>,
    );
    expect(screen.getByRole('heading', { level: 1, name: title })).toBeInTheDocument();
    expect(screen.getByText('Hello World!')).toBeInTheDocument();
  });
});
