import type { Profile } from '../schemas/profileSchemas';
import {
  StyledEditButton,
  StyledHeader,
  StyledHeading,
  StyledList,
  StyledRow,
  StyledSection,
  StyledTerm,
  StyledValue,
} from './ProfileDetails.styles';

export interface ProfileDetailsProps {
  profile: Pick<Profile, 'first_name' | 'last_name' | 'email' | 'username'>;
  onEdit: () => void;
}

export const ProfileDetails = ({ profile, onEdit }: ProfileDetailsProps) => {
  const rows: { label: string; value: string | null }[] = [
    { label: 'First name', value: profile.first_name },
    { label: 'Last name', value: profile.last_name },
    { label: 'Email', value: profile.email },
    { label: 'Username', value: profile.username },
  ];

  return (
    <StyledSection aria-labelledby="profile-details-heading">
      <StyledHeader>
        <StyledHeading id="profile-details-heading">Profile details</StyledHeading>
        <StyledEditButton type="button" onClick={onEdit}>
          Edit
        </StyledEditButton>
      </StyledHeader>
      <StyledList>
        {rows.map(({ label, value }) => (
          <StyledRow key={label}>
            <StyledTerm>{label}</StyledTerm>
            <StyledValue $placeholder={!value}>{value || 'Not set'}</StyledValue>
          </StyledRow>
        ))}
      </StyledList>
    </StyledSection>
  );
};
