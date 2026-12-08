import { describe, expect, it } from 'vitest';
import { isItemActive, settingsNavigation } from '../navigation';

const items = settingsNavigation.flatMap((group) => group.items);
const find = (label: string) => {
  const item = items.find((i) => i.label === label);
  if (!item) throw new Error(`no item ${label}`);
  return item;
};

describe('settings navigation', () => {
  it('has the Profile and Account Settings groups', () => {
    expect(settingsNavigation.map((g) => g.label)).toEqual(['Profile', 'Account Settings']);
    expect(items.map((i) => i.label)).toEqual([
      'Personal Information',
      'Skills',
      'Change Password',
    ]);
  });

  it('treats Personal Information as active on the profile page without a fragment', () => {
    expect(isItemActive(find('Personal Information'), '/settings/profile', '')).toBe(true);
    expect(isItemActive(find('Skills'), '/settings/profile', '')).toBe(false);
  });

  it('follows the fragment on the profile page', () => {
    expect(isItemActive(find('Skills'), '/settings/profile', '#skills')).toBe(true);
    expect(isItemActive(find('Personal Information'), '/settings/profile', '#skills')).toBe(false);
  });

  it('activates Change Password only on the account page', () => {
    expect(isItemActive(find('Change Password'), '/settings/account', '')).toBe(true);
    expect(isItemActive(find('Change Password'), '/settings/profile', '')).toBe(false);
    expect(isItemActive(find('Skills'), '/settings/account', '#skills')).toBe(false);
  });
});
