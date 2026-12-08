import type { ComponentType } from 'react';
import { LockIcon, SkillsIcon, UserIcon } from '../icons';

export interface SettingsNavItem {
  label: string;
  /** Route path, optionally with a `#fragment` naming a section of that page. */
  to: string;
  icon: ComponentType;
}

export interface SettingsNavGroup {
  label: string;
  items: readonly SettingsNavItem[];
}

/** Section the Profile page shows first, and the one it falls back to without a fragment. */
export const DEFAULT_PROFILE_SECTION = 'personal-information';

export const settingsNavigation: readonly SettingsNavGroup[] = [
  {
    label: 'Profile',
    items: [
      {
        label: 'Personal Information',
        to: '/settings/profile#personal-information',
        icon: UserIcon,
      },
      { label: 'Skills', to: '/settings/profile#skills', icon: SkillsIcon },
    ],
  },
  {
    label: 'Account Settings',
    items: [{ label: 'Change Password', to: '/settings/account', icon: LockIcon }],
  },
];

/** Whether `item` is the current location. Profile items are told apart by the URL fragment. */
export const isItemActive = (item: SettingsNavItem, pathname: string, hash: string): boolean => {
  const [path, fragment] = item.to.split('#');
  if (path !== pathname) return false;
  if (fragment === undefined) return true;
  const current = hash.replace(/^#/, '') || DEFAULT_PROFILE_SECTION;
  return current === fragment;
};
