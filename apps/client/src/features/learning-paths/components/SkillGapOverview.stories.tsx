import type { Meta, StoryObj } from '@storybook/react-vite';
import type { GapConcept, Overview } from '../schemas/overviewSchemas';
import { SkillGapOverview } from './SkillGapOverview';

const concept = (id: number, level: GapConcept['level'], addressed: boolean): GapConcept => ({
  id,
  name: `Concept ${id}`,
  description: `Description of concept ${id}`,
  level,
  category: 'general',
  learning_status: 'new',
  learning_action: 'learn',
  explanation: '',
  addressed,
});

const gap: Overview['gap'] = {
  empty: false,
  existing_skills: [
    { name: 'JavaScript', level: 'advanced' },
    { name: 'Python', level: 'intermediate' },
  ],
  target_skill: { id: 1, name: 'Go' },
  current_level: '',
  target_level: 'advanced',
  groups: {
    basic: [concept(1, 'basic', true), concept(2, 'basic', true)],
    intermediate: [concept(3, 'intermediate', true)],
    advanced: [concept(4, 'advanced', false)],
  },
  known: [concept(5, 'basic', false)],
  how_addressed: 'This path covers 3 of 4 gap concepts across 3 levels with 3 tasks.',
};

const meta = {
  title: 'Learning paths/SkillGapOverview',
  component: SkillGapOverview,
  args: { gap },
} satisfies Meta<typeof SkillGapOverview>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const EmptyGap: Story = {
  args: {
    gap: {
      ...gap,
      empty: true,
      groups: { basic: [], intermediate: [], advanced: [] },
      how_addressed: '',
    },
  },
};
