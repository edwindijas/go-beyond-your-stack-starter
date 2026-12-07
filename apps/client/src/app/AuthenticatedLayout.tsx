import { useNavigate } from 'react-router';
import { useAuth } from '@/features/auth';
import { AppShell } from '@/layout/shell';
import { displayName, initialsOf } from '@/layout/user-menu';

export const AuthenticatedLayout = () => {
  const { user, signOut, signOutPending } = useAuth();
  const navigate = useNavigate();

  if (user === null) {
    return null;
  }

  const handleLogout = async (): Promise<void> => {
    try {
      await signOut();
    } catch {
      // The session is cleared locally whether or not the server call succeeded.
    }
    void navigate('/signin', { replace: true });
  };

  return (
    <AppShell
      user={{
        name: displayName(user.first_name, user.last_name, user.email),
        initials: initialsOf(user.first_name, user.last_name, user.email),
      }}
      onLogout={() => void handleLogout()}
      logoutPending={signOutPending}
    />
  );
};
