import { Navigate, Outlet } from 'react-router';
import { useAuth } from '../hooks/useAuth';
import { StyledLoading } from './RouteGuard.styles';

const Loading = () => (
  <StyledLoading role="status" aria-live="polite">
    Loading…
  </StyledLoading>
);

export const RequireAuth = () => {
  const { state } = useAuth();
  if (state === 'loading') return <Loading />;
  if (state === 'unauthenticated') return <Navigate to="/signin" replace />;
  return <Outlet />;
};

export const RequireGuest = () => {
  const { state } = useAuth();
  if (state === 'loading') return <Loading />;
  if (state === 'authenticated') return <Navigate to="/dashboard" replace />;
  return <Outlet />;
};
