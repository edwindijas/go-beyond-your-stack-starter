export interface MenuLink {
  label: string;
  to: string;
}

export const menuLinks: readonly MenuLink[] = [
  { label: 'Edit Profile', to: '/settings/profile' },
  { label: 'Account Settings', to: '/settings/account' },
];
