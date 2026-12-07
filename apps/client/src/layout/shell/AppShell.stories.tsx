import type { Meta, StoryObj } from '@storybook/react-vite';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { AppShell } from './AppShell';

const meta = {
  title: 'Layout/AppShell',
  component: AppShell,
  parameters: { layout: 'fullscreen' },
  args: {
    user: { name: 'Ada Lovelace', initials: 'AL' },
    onLogout: () => undefined,
  },
} satisfies Meta<typeof AppShell>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  render: (args) => {
    const router = createMemoryRouter(
      [
        {
          path: '/',
          element: <AppShell {...args} />,
          children: [{ path: 'dashboard', element: <p>Page content</p> }],
        },
      ],
      { initialEntries: ['/dashboard'] },
    );
    return <RouterProvider router={router} />;
  },
};

export const LogoutPending: Story = {
  args: { logoutPending: true },
  render: Default.render,
};
