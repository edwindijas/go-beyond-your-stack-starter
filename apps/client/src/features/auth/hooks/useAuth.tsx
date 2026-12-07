import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { createContext, useContext, useEffect, useMemo } from 'react';
import type { ReactNode } from 'react';

import { ApiError, authApi } from '../api/authApi';
import type { AuthData, SafeUser, SignInBody, SignUpBody } from '../api/authApi';
import { sessionStore } from '../session/sessionStore';

export type AuthState = 'loading' | 'authenticated' | 'unauthenticated';

export const authKeys = {
  all: ['auth'] as const,
  me: ['auth', 'me'] as const,
};

export interface AuthContextValue {
  state: AuthState;
  user: SafeUser | null;
  /** Error from the Current_User query (network, 5xx or 401). */
  error: Error | null;
  signIn: (body: SignInBody) => Promise<AuthData>;
  signUp: (body: SignUpBody) => Promise<AuthData>;
  signOut: () => Promise<void>;
  signInPending: boolean;
  signUpPending: boolean;
  signOutPending: boolean;
  signInError: Error | null;
  signUpError: Error | null;
  signOutError: Error | null;
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined);

const isUnauthorized = (err: unknown): boolean => err instanceof ApiError && err.status === 401;

interface AuthProviderProps {
  children: ReactNode;
}

export const AuthProvider = ({ children }: AuthProviderProps) => {
  const queryClient = useQueryClient();

  // `null` data means an explicit sign-out; `undefined` means not loaded yet.
  const me = useQuery<SafeUser | null, Error>({
    queryKey: authKeys.me,
    queryFn: authApi.getMe,
    retry: false,
  });

  const clearSession = (): void => {
    sessionStore.clear();
    // Keep the me query itself so its observer can report the new state.
    queryClient.removeQueries({
      predicate: (q) => q.queryKey[0] !== 'auth' || q.queryKey[1] !== 'me',
    });
  };

  const signInMutation = useMutation<AuthData, Error, SignInBody>({
    mutationFn: authApi.signIn,
    onSuccess: (data) => {
      queryClient.setQueryData(authKeys.me, data.user);
    },
  });

  const signUpMutation = useMutation<AuthData, Error, SignUpBody>({
    mutationFn: authApi.signUp,
    onSuccess: (data) => {
      queryClient.setQueryData(authKeys.me, data.user);
    },
  });

  const signOutMutation = useMutation<void, Error, void>({
    mutationFn: () => authApi.signOut(sessionStore.get()),
    onSettled: () => {
      clearSession();
      queryClient.setQueryData(authKeys.me, null);
    },
  });

  // A 401 from the me query (including a failed silent refresh) ends the session.
  const meError = me.error;
  useEffect(() => {
    if (isUnauthorized(meError)) {
      sessionStore.clear();
      queryClient.removeQueries({
        predicate: (q) => q.queryKey[0] !== 'auth' || q.queryKey[1] !== 'me',
      });
    }
  }, [meError, queryClient]);

  let derived: AuthState;
  if (isUnauthorized(me.error)) {
    derived = 'unauthenticated';
  } else if (me.data) {
    derived = 'authenticated';
  } else if (me.data === null) {
    derived = 'unauthenticated';
  } else if (me.isError) {
    derived = 'unauthenticated';
  } else {
    derived = 'loading';
  }

  // Network/5xx failures keep the previous state: React Query retains the last
  // data (user or explicit sign-out null) when a refetch fails, so `derived`
  // already reflects it. With no previous data, the state is unauthenticated.
  const state = derived;

  const { mutateAsync: signInAsync } = signInMutation;
  const { mutateAsync: signUpAsync } = signUpMutation;
  const { mutateAsync: signOutAsync } = signOutMutation;

  const value = useMemo<AuthContextValue>(
    () => ({
      state,
      user: state === 'authenticated' ? (me.data ?? null) : null,
      error: me.error,
      signIn: signInAsync,
      signUp: signUpAsync,
      signOut: () => signOutAsync(),
      signInPending: signInMutation.isPending,
      signUpPending: signUpMutation.isPending,
      signOutPending: signOutMutation.isPending,
      signInError: signInMutation.error,
      signUpError: signUpMutation.error,
      signOutError: signOutMutation.error,
    }),
    [
      state,
      me.data,
      me.error,
      signInAsync,
      signUpAsync,
      signOutAsync,
      signInMutation.isPending,
      signUpMutation.isPending,
      signOutMutation.isPending,
      signInMutation.error,
      signUpMutation.error,
      signOutMutation.error,
    ],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
};

export const useAuth = (): AuthContextValue => {
  const ctx = useContext(AuthContext);
  if (ctx === undefined) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return ctx;
};
