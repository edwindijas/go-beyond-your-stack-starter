import { analysis, colors, fonts, spacing, status } from './tokens';

export const theme = { colors, spacing, fonts, status, analysis } as const;

export type AppTheme = typeof theme;
