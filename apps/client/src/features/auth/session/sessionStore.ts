// In-memory refresh token holder. Deliberately never touches
// localStorage, sessionStorage, cookies or IndexedDB (Requirement 9.2).
let refreshToken: string | null = null;

export const sessionStore = {
  get: (): string | null => refreshToken,
  set: (token: string): void => {
    refreshToken = token;
  },
  clear: (): void => {
    refreshToken = null;
  },
};
