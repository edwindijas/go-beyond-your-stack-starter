import { useNavigate } from 'react-router';
import { useAuth } from '../hooks/useAuth';
import { StyledLogoutButton } from './LogoutButton.styles';

export const LogoutButton = () => {
  const { signOut, signOutPending } = useAuth();
  const navigate = useNavigate();

  const handleClick = async (): Promise<void> => {
    try {
      await signOut();
    } catch {
      // The session is cleared locally whether or not the server call succeeded.
    }
    void navigate('/signin', { replace: true });
  };

  return (
    <StyledLogoutButton type="button" disabled={signOutPending} onClick={() => void handleClick()}>
      Log out
    </StyledLogoutButton>
  );
};
