import { useEffect, useState } from 'react';
import { ChangePasswordForm } from '../components/ChangePasswordForm';
import {
  StyledHeader,
  StyledNotice,
  StyledPage,
  StyledSubtitle,
  StyledTitle,
} from './AccountSettingsPage.styles';

const NOTICE_MS = 5000;

export const AccountSettingsPage = () => {
  const [success, setSuccess] = useState<string | null>(null);

  useEffect(() => {
    if (!success) return;
    const timer = setTimeout(() => setSuccess(null), NOTICE_MS);
    return () => clearTimeout(timer);
  }, [success]);

  return (
    <StyledPage>
      <StyledHeader>
        <StyledTitle>Change Password</StyledTitle>
        <StyledSubtitle>Update your password to keep your account secure.</StyledSubtitle>
      </StyledHeader>
      {success ? <StyledNotice role="status">{success}</StyledNotice> : null}
      <ChangePasswordForm onSuccess={setSuccess} />
    </StyledPage>
  );
};
