import { useSearchParams } from 'react-router';
import { GapStates, LevelSection, SummaryCards, TargetSkillSelect } from '../components';
import { useGapAnalysis } from '../hooks/useGapAnalysis';
import type { ConceptLevel, GapAnalysis } from '../schemas/skillGapSchemas';
import { buildParentNameLookup, CONCEPT_LEVELS, groupByLevel } from '../utils/groupByLevel';
import {
  StyledPage,
  StyledPageHeader,
  StyledPageTitle,
  StyledSections,
  StyledSubtitle,
} from './SkillGapPage.styles';

const LEVEL_TITLES: Record<ConceptLevel, string> = {
  basic: 'Basic',
  intermediate: 'Intermediate',
  advanced: 'Advanced',
};

const parseTarget = (value: string | null): number | undefined => {
  if (value === null || !/^\d+$/.test(value)) return undefined;
  const id = Number(value);
  return Number.isSafeInteger(id) && id > 0 ? id : undefined;
};

/** The first level with something to learn or adapt, if any. */
const firstOpenLevel = (levels: GapAnalysis['levels']): ConceptLevel | undefined =>
  CONCEPT_LEVELS.find((level) => levels[level].new + levels[level].adapt_and_fill_gaps > 0);

export const SkillGapPage = () => {
  const [searchParams, setSearchParams] = useSearchParams();
  const targetId = parseTarget(searchParams.get('target'));
  const analysis = useGapAnalysis(targetId);

  const selectTarget = (skillId: number) => {
    setSearchParams({ target: String(skillId) });
  };

  const renderBody = () => {
    if (targetId === undefined) return <GapStates state="no-target" />;
    if (analysis.isError) {
      return <GapStates state="error" onRetry={() => void analysis.refetch()} />;
    }
    if (!analysis.data) return <GapStates state="loading" />;

    const data = analysis.data;
    if (data.concepts.length === 0) return <GapStates state="empty" />;

    const grouped = groupByLevel(data.concepts);
    const parentNames = buildParentNameLookup(data.concepts);
    const openLevel = firstOpenLevel(data.levels);
    return (
      <>
        <SummaryCards summary={data.summary} levels={data.levels} />
        <StyledSections>
          {CONCEPT_LEVELS.map((level) => (
            <LevelSection
              key={`${data.target_skill.id}-${level}`}
              title={LEVEL_TITLES[level]}
              counts={data.levels[level]}
              concepts={grouped[level]}
              parentNames={parentNames}
              initialExpanded={level === openLevel}
            />
          ))}
        </StyledSections>
      </>
    );
  };

  return (
    <StyledPage>
      <StyledPageHeader>
        <StyledPageTitle>Skill Gap</StyledPageTitle>
        <StyledSubtitle>See which concepts you already know and which are new.</StyledSubtitle>
      </StyledPageHeader>
      <TargetSkillSelect value={targetId} onChange={selectTarget} />
      {renderBody()}
    </StyledPage>
  );
};
