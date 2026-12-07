import { useParams } from 'react-router';
import { DetailStatus } from '../components/DetailStatus';
import { LearningPathDetail } from '../components/LearningPathDetail';
import { useLearnableSkills } from '../hooks/useLearnableSkills';
import { parseId } from '../utils/parseId';

/** `/learning-path/path/:pathId`, where `pathId` is a `skills.id`. */
export function NewPathDetailPage() {
  const { pathId } = useParams();
  const skills = useLearnableSkills();
  const id = parseId(pathId);
  const skill = id === null ? undefined : skills.data?.find((s) => s.id === id);

  if (!skill) {
    return (
      <DetailStatus
        isPending={skills.isPending}
        isError={skills.isError}
        errorMessage={skills.error?.message}
        onRetry={() => void skills.refetch()}
      />
    );
  }
  return <LearningPathDetail name={skill.name} type={skill.type} mode="new" />;
}
