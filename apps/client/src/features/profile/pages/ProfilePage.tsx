import { useState } from 'react';

import { AddSkillModal } from '../components/AddSkillModal';
import { EditProfileModal } from '../components/EditProfileModal';
import { EditSkillModal } from '../components/EditSkillModal';
import { ProfileDetails } from '../components/ProfileDetails';
import { SkillsSection } from '../components/SkillsSection';
import { StatusMessage } from '../components/StatusMessage';
import { useProfile } from '../hooks/useProfile';
import type { UserSkillEntry } from '../schemas/profileSchemas';
import {
  StyledDivider,
  StyledErrorBlock,
  StyledLoading,
  StyledPage,
  StyledPageHeader,
  StyledPageTitle,
  StyledRetryButton,
  StyledSubtitle,
} from './ProfilePage.styles';

export const ProfilePage = () => {
  const { data: profile, isPending, isError, error, refetch } = useProfile();
  const [editingProfile, setEditingProfile] = useState(false);
  const [addingSkill, setAddingSkill] = useState(false);
  const [editingSkill, setEditingSkill] = useState<UserSkillEntry | null>(null);
  const [success, setSuccess] = useState<string | null>(null);

  return (
    <StyledPage>
      <StyledPageHeader>
        <StyledPageTitle>Profile</StyledPageTitle>
        <StyledSubtitle>Manage your personal information and skills.</StyledSubtitle>
      </StyledPageHeader>

      {success ? <StatusMessage variant="success" message={success} /> : null}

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
          <StyledRetryButton type="button" onClick={() => void refetch()}>
            Retry
          </StyledRetryButton>
        </StyledErrorBlock>
      ) : null}

      {profile ? (
        <>
          <ProfileDetails profile={profile} onEdit={() => setEditingProfile(true)} />
          <StyledDivider />
          <SkillsSection
            skills={profile.skills}
            onAdd={() => setAddingSkill(true)}
            onEdit={setEditingSkill}
          />
          <EditProfileModal
            open={editingProfile}
            profile={profile}
            onClose={() => setEditingProfile(false)}
            onSuccess={setSuccess}
          />
          <AddSkillModal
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
