import type { Meta, StoryObj } from '@storybook/react-vite';
import { SkillsSection } from './SkillsSection';

const meta = {
  title: 'Features/Profile/SkillsSection',
  component: SkillsSection,
  args: { onAdd: () => {}, onEdit: () => {} },
} satisfies Meta<typeof SkillsSection>;

export default meta;
type Story = StoryObj<typeof meta>;

const entry = (
  id: string,
  name: string,
  skill_level: 'basic' | 'intermediate' | 'advanced',
  locked: boolean,
) => ({
  id,
  skill: { id: Number(id), name, type: 'language' },
  skill_level,
  locked,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
});

export const WithSkills: Story = {
  args: {
    skills: [
      entry('1', 'Go', 'advanced', true),
      entry('2', 'React', 'intermediate', false),
      entry('3', 'SQL', 'basic', false),
    ],
  },
};

export const Empty: Story = { args: { skills: [] } };
