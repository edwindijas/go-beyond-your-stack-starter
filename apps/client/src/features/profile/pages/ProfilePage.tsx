import { useEffect, useState } from 'react';
import { Button } from '@/components/Button';
import { EditSkillModal } from '../components/EditSkillModal';
import { PersonalInformation } from '../components/PersonalInformation';
import { SkillPicker } from '../components/SkillPicker';
import { SkillsSection } from '../components/SkillsSection';
import { StatusMessage } from '../components/StatusMessage';
import { useProfile } from '../hooks/useProfile';
import type { UserSkillEntry } from '../schemas/profileSchemas';
import {
  StyledDivider,
  StyledErrorBlock,
  StyledLoading,
  StyledNotice,
  StyledPage,
  StyledPageHeader,
  StyledPageTitle,
  StyledSubtitle,
} from './ProfilePage.styles';

const NOTICE_MS = 5000;

export const ProfilePage = () => {
  const { data: profile, isPending, isError, error, refetch } = useProfile();
  const [addingSkill, setAddingSkill] = useState(false);
  const [editingSkill, setEditingSkill] = useState<UserSkillEntry | null>(null);
  const [success, setSuccess] = useState<string | null>(null);

  // The notice is only a confirmation, so it clears itself.
  useEffect(() => {
    if (!success) return;
    const timer = setTimeout(() => setSuccess(null), NOTICE_MS);
    return () => clearTimeout(timer);
  }, [success]);

  return (
    <StyledPage>
      <StyledPageHeader>
        <StyledPageTitle>Profile</StyledPageTitle>
        <StyledSubtitle>Manage your personal information and skills.</StyledSubtitle>
      </StyledPageHeader>

      {success ? (
        <StyledNotice>
          <StatusMessage variant="success" message={success} />
        </StyledNotice>
      ) : null}

      {isPending ? (
        <StyledLoading role="status" aria-busy="true">
          Loading profile…
        </StyledLoading>
      ) : null}

      {isError ? (
        <StyledErrorBlock>
          <StatusMessage
            variant="error"
            message={error.message || 'Could not load your profile.'}
          />
          <Button onClick={() => void refetch()}>Retry</Button>
        </StyledErrorBlock>
      ) : null}

      {profile ? (
        <>
          <PersonalInformation profile={profile} onSuccess={setSuccess} />
          <StyledDivider />
          <SkillsSection
            skills={profile.skills}
            onAdd={() => setAddingSkill(true)}
            onEdit={setEditingSkill}
          />
          <SkillPicker
            open={addingSkill}
            onClose={() => setAddingSkill(false)}
            onSuccess={setSuccess}
          />
          {editingSkill ? (
            <EditSkillModal
              open
              skill={editingSkill}
              onClose={() => setEditingSkill(null)}
              onSuccess={setSuccess}
            />
          ) : null}
        </>
      ) : null}
    </StyledPage>
  );
};
