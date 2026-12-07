import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { sessionStore } from '../session/sessionStore';
import { ApiError, authApi, resetRefreshState } from './authApi';

const user = {
  id: 'u1',
  first_name: 'Ada',
  last_name: 'Lovelace',
  username: null,
  email: 'ada@example.com',
  is_active: true,
  email_verified_at: null,
  last_login_at: null,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
};

const authData = {
  user,
  access_token: 'ACCESS-SECRET',
  access_token_expires_at: '2026-02-01T00:00:00Z',
  refresh_token: 'REFRESH-1',
  refresh_token_expires_at: '2026-03-01T00:00:00Z',
  token_type: 'Bearer',
};

const envelope = (data: unknown, status = 200, success = true, message = 'ok'): Response =>
  new Response(JSON.stringify({ success, message, data }), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

const signInBody = { email: 'ada@example.com', password: 'password1' };
const signUpBody = {
  first_name: 'Ada',
  last_name: 'Lovelace',
  email: 'ada@example.com',
  password: 'password1',
};

describe('authApi', () => {
  let fetchMock: ReturnType<typeof vi.fn>;

  const lastCall = (): [string, RequestInit] => {
    const call = fetchMock.mock.calls.at(-1) as [string, RequestInit];
    return call;
  };
  const headersOf = (init: RequestInit): Headers => new Headers(init.headers);

  beforeEach(() => {
    fetchMock = vi.fn();
    vi.stubGlobal('fetch', fetchMock);
    sessionStore.clear();
    resetRefreshState();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.unstubAllEnvs();
    sessionStore.clear();
  });

  const cases: {
    name: string;
    url: string;
    method: string;
    hasBody: boolean;
    responseData: unknown;
    call: () => Promise<unknown>;
  }[] = [
    {
      name: 'signUp',
      url: '/api/v1/auth/signup',
      method: 'POST',
      hasBody: true,
      responseData: authData,
      call: () => authApi.signUp(signUpBody),
    },
    {
      name: 'signIn',
      url: '/api/v1/auth/signin',
      method: 'POST',
      hasBody: true,
      responseData: authData,
      call: () => authApi.signIn(signInBody),
    },
    {
      name: 'signOut',
      url: '/api/v1/auth/signout',
      method: 'POST',
      hasBody: true,
      responseData: null,
      call: () => authApi.signOut('REFRESH-1'),
    },
    {
      name: 'refresh',
      url: '/api/v1/auth/refresh',
      method: 'POST',
      hasBody: true,
      responseData: authData,
      call: () => {
        sessionStore.set('REFRESH-0');
        return authApi.refresh();
      },
    },
    {
      name: 'getMe',
      url: '/api/v1/auth/me',
      method: 'GET',
      hasBody: false,
      responseData: user,
      call: () => authApi.getMe(),
    },
  ];

  describe.each(cases)('$name', ({ url, method, hasBody, responseData, call }) => {
    it('sends the expected request', async () => {
      fetchMock.mockImplementation(() => Promise.resolve(envelope(responseData)));
      await call();

      const [calledUrl, init] = lastCall();
      expect(calledUrl).toBe(url);
      expect(init.method).toBe(method);
      expect(init.credentials).toBe('include');
      const headers = headersOf(init);
      expect(headers.has('Authorization')).toBe(false);
      if (hasBody) {
        expect(headers.get('Content-Type')).toBe('application/json');
        expect(typeof init.body).toBe('string');
      } else {
        expect(init.body).toBeUndefined();
      }
    });

    it('prefixes the URL with VITE_API_BASE_URL', async () => {
      vi.stubEnv('VITE_API_BASE_URL', 'https://api.example.test');
      fetchMock.mockImplementation(() => Promise.resolve(envelope(responseData)));
      await call();
      expect(lastCall()[0]).toBe(`https://api.example.test${url}`);
    });

    it('throws ApiError with status and message on a non-2xx response', async () => {
      fetchMock.mockImplementation(() =>
        Promise.resolve(envelope(null, 422, false, 'Invalid input')),
      );
      const err = await call().catch((e: unknown) => e);
      expect(err).toBeInstanceOf(ApiError);
      expect((err as ApiError).status).toBe(422);
      expect((err as ApiError).message).toBe('Invalid input');
      expect((err as ApiError).isNetworkError).toBe(false);
    });

    it('throws a network ApiError when fetch rejects', async () => {
      fetchMock.mockRejectedValue(new TypeError('Failed to fetch'));
      const err = await call().catch((e: unknown) => e);
      expect(err).toBeInstanceOf(ApiError);
      expect((err as ApiError).isNetworkError).toBe(true);
      expect((err as ApiError).status).toBe(0);
    });

    it('throws a generic ApiError when the body is not an envelope', async () => {
      fetchMock.mockImplementation(() =>
        Promise.resolve(new Response(JSON.stringify({ hello: 'world' }), { status: 200 })),
      );
      const err = await call().catch((e: unknown) => e);
      expect(err).toBeInstanceOf(ApiError);
      expect((err as ApiError).message).toBe('Unexpected response from server');
    });

    it('throws a generic ApiError when the body is not JSON', async () => {
      fetchMock.mockImplementation(() => Promise.resolve(new Response('<html>', { status: 502 })));
      const err = await call().catch((e: unknown) => e);
      expect(err).toBeInstanceOf(ApiError);
      expect((err as ApiError).status).toBe(502);
      expect((err as ApiError).message).toBe('Unexpected response from server');
    });
  });

  describe('request bodies', () => {
    it('signUp and signIn send the given fields as JSON', async () => {
      fetchMock.mockImplementation(() => Promise.resolve(envelope(authData)));
      await authApi.signUp(signUpBody);
      expect(JSON.parse(lastCall()[1].body as string)).toEqual(signUpBody);
      await authApi.signIn(signInBody);
      expect(JSON.parse(lastCall()[1].body as string)).toEqual(signInBody);
    });

    it('signOut sends the refresh token, or an empty string when null', async () => {
      fetchMock.mockImplementation(() => Promise.resolve(envelope(null)));
      await authApi.signOut('REFRESH-1');
      expect(JSON.parse(lastCall()[1].body as string)).toEqual({ refresh_token: 'REFRESH-1' });
      await authApi.signOut(null);
      expect(JSON.parse(lastCall()[1].body as string)).toEqual({ refresh_token: '' });
    });

    it('refresh sends the stored refresh token', async () => {
      sessionStore.set('REFRESH-0');
      fetchMock.mockImplementation(() => Promise.resolve(envelope(authData)));
      await authApi.refresh();
      expect(JSON.parse(lastCall()[1].body as string)).toEqual({ refresh_token: 'REFRESH-0' });
    });
  });

  describe('success results', () => {
    it('signUp and signIn return typed auth data', async () => {
      fetchMock.mockImplementation(() => Promise.resolve(envelope(authData)));
      await expect(authApi.signUp(signUpBody)).resolves.toEqual(authData);
      await expect(authApi.signIn(signInBody)).resolves.toEqual(authData);
    });

    it('getMe returns the user', async () => {
      fetchMock.mockImplementation(() => Promise.resolve(envelope(user)));
      await expect(authApi.getMe()).resolves.toEqual(user);
    });

    it('signOut resolves with no value', async () => {
      fetchMock.mockImplementation(() => Promise.resolve(envelope(null)));
      await expect(authApi.signOut('REFRESH-1')).resolves.toBeUndefined();
    });
  });

  describe('invalid data shape', () => {
    it('signIn rejects data missing required fields', async () => {
      fetchMock.mockImplementation(() => Promise.resolve(envelope({ user })));
      await expect(authApi.signIn(signInBody)).rejects.toBeInstanceOf(ApiError);
      expect(sessionStore.get()).toBeNull();
    });

    it('signUp rejects data with a wrong field type', async () => {
      fetchMock.mockImplementation(() =>
        Promise.resolve(envelope({ ...authData, refresh_token: 42 })),
      );
      await expect(authApi.signUp(signUpBody)).rejects.toBeInstanceOf(ApiError);
      expect(sessionStore.get()).toBeNull();
    });

    it('getMe rejects a malformed user', async () => {
      fetchMock.mockImplementation(() => Promise.resolve(envelope({ id: 1 })));
      await expect(authApi.getMe()).rejects.toBeInstanceOf(ApiError);
    });

    it('refresh rejects malformed data and keeps the old token', async () => {
      sessionStore.set('REFRESH-0');
      fetchMock.mockImplementation(() => Promise.resolve(envelope({ nope: true })));
      await expect(authApi.refresh()).rejects.toBeInstanceOf(ApiError);
      expect(sessionStore.get()).toBe('REFRESH-0');
    });
  });

  describe('token handling', () => {
    it.each([
      ['signIn', () => authApi.signIn(signInBody)],
      ['signUp', () => authApi.signUp(signUpBody)],
    ])('%s stores the refresh token in the session store', async (_name, call) => {
      fetchMock.mockImplementation(() => Promise.resolve(envelope(authData)));
      await call();
      expect(sessionStore.get()).toBe('REFRESH-1');
    });

    it('does not store the refresh token when signIn fails', async () => {
      fetchMock.mockImplementation(() =>
        Promise.resolve(envelope(null, 401, false, 'Invalid credentials')),
      );
      await expect(authApi.signIn(signInBody)).rejects.toBeInstanceOf(ApiError);
      expect(sessionStore.get()).toBeNull();
    });

    it('never stores the access token in the session store or browser storage', async () => {
      const localSet = vi.spyOn(Storage.prototype, 'setItem');
      const cookieSet = vi.spyOn(document, 'cookie', 'set');
      fetchMock.mockImplementation(() => Promise.resolve(envelope(authData)));

      await authApi.signIn(signInBody);

      expect(sessionStore.get()).toBe('REFRESH-1');
      expect(sessionStore.get()).not.toBe(authData.access_token);
      expect(localSet).not.toHaveBeenCalled();
      expect(cookieSet).not.toHaveBeenCalled();
      expect(JSON.stringify(Object.entries(window.localStorage))).not.toContain('ACCESS-SECRET');
      expect(JSON.stringify(Object.entries(window.sessionStorage))).not.toContain('ACCESS-SECRET');
      localSet.mockRestore();
      cookieSet.mockRestore();
    });

    it('does not send the access token or refresh token in an Authorization header', async () => {
      sessionStore.set('REFRESH-0');
      fetchMock.mockImplementation(() => Promise.resolve(envelope(user)));
      await authApi.getMe();
      expect(headersOf(lastCall()[1]).has('Authorization')).toBe(false);
    });
  });
});
