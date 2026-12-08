import type { AvailableSkill } from './schemas/profileSchemas';

/**
 * Names of widely used skills, in display order. They only rank skills that
 * the server's catalogue already returned; a name the catalogue does not
 * contain is skipped. The catalogue spells React as "React.js" and Go as
 * "Golang".
 */
export const POPULAR_SKILL_NAMES: readonly string[] = [
  'JavaScript',
  'TypeScript',
  'React.js',
  'Node.js',
  'Python',
  'Golang',
  'PHP',
  'Java',
  'C++',
  'SQL',
  'HTML',
  'CSS',
  'Next.js',
  'Docker',
];

const CATEGORY_LABELS: Readonly<Record<string, string>> = {
  language: 'Languages',
  framework: 'Frameworks',
  library: 'Libraries',
  tool: 'Tools',
  database: 'Databases',
  cloud: 'Cloud',
  platform: 'Platforms',
  concept: 'Concepts',
  methodology: 'Methodologies',
  specialization: 'Specializations',
  technology: 'Technologies',
};

const capitalise = (value: string): string => value.charAt(0).toUpperCase() + value.slice(1);

/** Plural heading for a skill type, such as `Frameworks`. */
export const categoryHeading = (type: string): string =>
  CATEGORY_LABELS[type] ?? `${capitalise(type)}s`;

/** Singular label for a skill type, such as `Framework`. */
export const categoryLabel = (type: string): string => capitalise(type);

export interface SkillSection {
  id: string;
  title: string;
  skills: AvailableSkill[];
}

const normalise = (value: string): string => value.trim().toLowerCase();

/** Case-insensitive substring match on the skill name. An empty query matches all skills. */
export const searchSkills = (
  skills: readonly AvailableSkill[],
  query: string,
): AvailableSkill[] => {
  const needle = normalise(query);
  return skills.filter((skill) => skill.name.toLowerCase().includes(needle));
};

/**
 * Groups skills for browsing: popular skills first, then one section per
 * type. A skill appears in exactly one section.
 */
export const buildSections = (skills: readonly AvailableSkill[]): SkillSection[] => {
  const byName = new Map(skills.map((skill) => [skill.name.toLowerCase(), skill]));
  const popular: AvailableSkill[] = [];
  for (const name of POPULAR_SKILL_NAMES) {
    const skill = byName.get(name.toLowerCase());
    if (skill) popular.push(skill);
  }
  const popularIds = new Set(popular.map((skill) => skill.id));

  const groups = new Map<string, AvailableSkill[]>();
  for (const skill of skills) {
    if (popularIds.has(skill.id)) continue;
    groups.set(skill.type, [...(groups.get(skill.type) ?? []), skill]);
  }

  const sections: SkillSection[] = [];
  if (popular.length > 0) {
    sections.push({ id: 'popular', title: 'Popular skills', skills: popular });
  }
  const typed = [...groups.entries()]
    .map(([type, list]) => ({ id: `type-${type}`, title: categoryHeading(type), skills: list }))
    .sort((a, b) => a.title.localeCompare(b.title));
  return [...sections, ...typed];
};
