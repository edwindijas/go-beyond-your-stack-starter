import { colors, fonts, spacing, status } from './tokens';

export const theme = { colors, spacing, fonts, status } as const;

export type AppTheme = typeof theme;
