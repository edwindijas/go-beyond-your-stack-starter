import { QueryError } from '../components/QueryError';
import { SkillCard } from '../components/SkillCard';
import { SkillGrid } from '../components/SkillGrid';
import { SkillGridSkeleton } from '../components/SkillGridSkeleton';
import { useLearnableSkills } from '../hooks/useLearnableSkills';
import { useUserPaths } from '../hooks/useUserPaths';
import { useUserSkills } from '../hooks/useUserSkills';
import { newPathRoute, userPathRoute } from '../utils/paths';
import { splitSkills } from '../utils/splitSkills';
import {
  StyledPage,
  StyledPageHeader,
  StyledPageTitle,
  StyledSubtitle,
} from './LearningPathsPage.styles';

export function LearningPathsPage() {
  const skills = useLearnableSkills();
  const paths = useUserPaths();
  const userSkills = useUserSkills();

  const failed = [skills, paths, userSkills].find((q) => q.isError);
  const retryAll = () => {
    void skills.refetch();
    void paths.refetch();
    void userSkills.refetch();
  };

  const renderBody = () => {
    if (failed) {
      return <QueryError message={failed.error?.message} onRetry={retryAll} />;
    }
    if (skills.data === undefined || paths.data === undefined || userSkills.data === undefined) {
      return <SkillGridSkeleton />;
    }
    const { continueLearning, explore } = splitSkills(skills.data, paths.data, userSkills.data);
    return (
      <>
        {continueLearning.length > 0 && (
          <SkillGrid title="Continue Learning">
            {continueLearning.map((p) => (
              <SkillCard
                key={p.id}
                name={p.skill.name}
                type={p.skill.type}
                to={userPathRoute(p.id)}
                variant="continue"
              />
            ))}
          </SkillGrid>
        )}
        <SkillGrid
          title="Explore Skills"
          isEmpty={explore.length === 0}
          emptyMessage="No other skills are available to learn right now. Check back soon."
        >
          {explore.map((s) => (
            <SkillCard
              key={s.id}
              name={s.name}
              type={s.type}
              to={newPathRoute(s.id)}
              variant="explore"
            />
          ))}
        </SkillGrid>
      </>
    );
  };

  return (
    <StyledPage>
      <StyledPageHeader>
        <StyledPageTitle>Learning Paths</StyledPageTitle>
        <StyledSubtitle>Pick up where you left off, or start something new.</StyledSubtitle>
      </StyledPageHeader>
      {renderBody()}
    </StyledPage>
  );
}
