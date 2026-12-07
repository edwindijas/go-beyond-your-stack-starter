import type { Meta, StoryObj } from '@storybook/react-vite';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { Shell } from './Shell';

const meta = {
  title: 'Layout/Shell',
  component: Shell,
  parameters: { layout: 'fullscreen' },
} satisfies Meta<typeof Shell>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  render: () => {
    const router = createMemoryRouter([
      { path: '/', Component: Shell, children: [{ index: true, element: <p>Page content</p> }] },
    ]);
    return <RouterProvider router={router} />;
  },
};
