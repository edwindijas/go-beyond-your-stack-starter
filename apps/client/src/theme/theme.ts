import { colors, fonts, spacing } from './tokens';

export const theme = { colors, spacing, fonts } as const;

export type AppTheme = typeof theme;
