import { z } from 'zod';

import {
  authDataSchema,
  envelopeSchema,
  signInSchema,
  signUpSchema,
  userSchema,
} from '../schemas/authSchemas';
import { sessionStore } from '../session/sessionStore';

export type SafeUser = z.infer<typeof userSchema>;
export type AuthData = z.infer<typeof authDataSchema>;
export type SignInBody = z.output<typeof signInSchema>;
export type SignUpBody = z.output<typeof signUpSchema>;

const GENERIC_MESSAGE = 'Unexpected response from server';

export class ApiError extends Error {
  readonly status: number;
  readonly isNetworkError: boolean;
  /** The `data` member of the error envelope, when the server sent one. */
  readonly data?: unknown;

  constructor(message: string, status: number, isNetworkError = false, data?: unknown) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.isNetworkError = isNetworkError;
    if (data !== undefined && data !== null) {
      this.data = data;
    }
  }
}

// Shared by concurrent 401s so only one refresh call is in flight (Requirement 8.3).
let refreshPromise: Promise<void> | null = null;

/** Clears the in-flight refresh state. Intended for tests. */
export const resetRefreshState = (): void => {
  refreshPromise = null;
};

// Read at call time so tests can stub the environment.
const baseUrl = (): string => import.meta.env.VITE_API_BASE_URL ?? '';

const jsonInit = (method: string, body?: unknown): RequestInit => ({
  method,
  headers: { 'Content-Type': 'application/json' },
  ...(body === undefined ? {} : { body: JSON.stringify(body) }),
});

const parseData = <T>(schema: z.ZodType<T>, data: unknown): T => {
  const parsed = schema.safeParse(data);
  if (!parsed.success) {
    throw new ApiError(GENERIC_MESSAGE, 200);
  }
  return parsed.data;
};

const raw = async (path: string, init: RequestInit): Promise<unknown> => {
  let res: Response;
  try {
    res = await fetch(`${baseUrl()}${path}`, { ...init, credentials: 'include' });
  } catch {
    throw new ApiError('Network error', 0, true);
  }
  const body: unknown = await res.json().catch(() => null);
  const envelope = envelopeSchema.safeParse(body);
  if (!envelope.success) {
    throw new ApiError(GENERIC_MESSAGE, res.status);
  }
  if (!res.ok) {
    throw new ApiError(envelope.data.message, res.status, false, envelope.data.data);
  }
  return envelope.data.data;
};

const doRefresh = async (): Promise<void> => {
  const token = sessionStore.get();
  if (!token) {
    throw new ApiError('Not signed in', 401);
  }
  const data = parseData(
    authDataSchema,
    await raw('/api/v1/auth/refresh', jsonInit('POST', { refresh_token: token })),
  );
  sessionStore.set(data.refresh_token);
};

const request = async (path: string, init: RequestInit, isAuthRoute = false): Promise<unknown> => {
  try {
    return await raw(path, init);
  } catch (err) {
    if (!(err instanceof ApiError) || err.status !== 401 || isAuthRoute) {
      throw err;
    }
    if (!sessionStore.get()) {
      throw err;
    }
    refreshPromise ??= doRefresh().finally(() => {
      refreshPromise = null;
    });
    await refreshPromise;
    // Retry once; a second 401 propagates without another refresh.
    return raw(path, init);
  }
};

/**
 * Authenticated request for other features. Sends cookies, unwraps the response
 * envelope and performs the single refresh-and-retry on a 401.
 */
export const apiRequest = (path: string, init: RequestInit = { method: 'GET' }): Promise<unknown> =>
  request(path, init);

/** `apiRequest` with a JSON body and `Content-Type: application/json`. */
export const jsonRequest = (method: string, path: string, body?: unknown): Promise<unknown> =>
  request(path, jsonInit(method, body));

const postAuth = async (path: string, body: unknown): Promise<AuthData> => {
  const data = parseData(authDataSchema, await request(path, jsonInit('POST', body), true));
  sessionStore.set(data.refresh_token);
  return data;
};

export interface ChangePasswordBody {
  current_password: string;
  new_password: string;
}

export const authApi = {
  signUp: (body: SignUpBody): Promise<AuthData> => postAuth('/api/v1/auth/signup', body),
  signIn: (body: SignInBody): Promise<AuthData> => postAuth('/api/v1/auth/signin', body),
  refresh: (): Promise<void> => doRefresh(),
  signOut: async (refreshToken: string | null): Promise<void> => {
    await request('/api/v1/auth/signout', jsonInit('POST', { refresh_token: refreshToken ?? '' }));
  },
  /**
   * Changes the signed-in user's password. The server revokes the old
   * sessions and returns a new one, whose refresh token replaces the stored one.
   */
  changePassword: async (body: ChangePasswordBody): Promise<void> => {
    const data = parseData(
      authDataSchema,
      await request('/api/v1/auth/change-password', jsonInit('POST', body)),
    );
    sessionStore.set(data.refresh_token);
  },
  getMe: async (): Promise<SafeUser> =>
    parseData(userSchema, await request('/api/v1/auth/me', { method: 'GET' })),
};
