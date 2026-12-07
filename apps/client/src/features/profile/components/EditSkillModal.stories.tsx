import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import type { UserSkillEntry } from '../schemas/profileSchemas';
import { EditSkillModal } from './EditSkillModal';

const client = new QueryClient();

const makeSkill = (locked: boolean): UserSkillEntry => ({
  id: 'u1',
  skill: { id: 1, name: 'Go', type: 'language' },
  skill_level: 'intermediate',
  locked,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
});

const Demo = ({ locked }: { locked: boolean }) => {
  const [open, setOpen] = useState(true);
  return (
    <QueryClientProvider client={client}>
      <button type="button" onClick={() => setOpen(true)}>
        Edit skill
      </button>
      <EditSkillModal
        open={open}
        skill={makeSkill(locked)}
        onClose={() => setOpen(false)}
        onSuccess={() => {}}
      />
    </QueryClientProvider>
  );
};

const meta = {
  title: 'Profile/EditSkillModal',
  component: EditSkillModal,
} satisfies Meta<typeof EditSkillModal>;
export default meta;
type Story = StoryObj<typeof meta>;

const args = {
  open: true,
  skill: makeSkill(false),
  onClose: () => {},
  onSuccess: () => {},
};

export const Unlocked: Story = { args, render: () => <Demo locked={false} /> };
export const Locked: Story = { args, render: () => <Demo locked /> };
