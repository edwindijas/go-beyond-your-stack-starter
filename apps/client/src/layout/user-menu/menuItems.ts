export interface MenuLink {
  label: string;
  to: string;
}

export const menuLinks: readonly MenuLink[] = [
  { label: 'Edit Profile', to: '/settings/profile' },
  { label: 'Edit Skills', to: '/settings/skills' },
  { label: 'Account Settings', to: '/settings/account' },
];
