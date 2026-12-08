export const colors = {
  background: '#ffffff',
  surface: '#f5f5f5',
  border: '#e5e5e5',
  mutedText: '#737373',
  text: '#0a0a0a',
  inverse: '#000000',
  danger: '#b91c1c',
  success: '#15803d',
  overlay: 'rgba(0, 0, 0, 0.5)',
} as const;

/** Foreground and background colours for the skill gap learning statuses. */
export const status = {
  new: { text: '#b91c1c', background: '#fef2f2' },
  adapt: { text: '#a16207', background: '#fefce8' },
  ignore: { text: '#15803d', background: '#f0fdf4' },
} as const;

/** Colours of the skill analysis classifications: covered (green), adapt (amber), new (blue). */
export const analysis = {
  covered: { text: '#15803d', background: '#f0fdf4', border: '#bbf7d0' },
  adapt: { text: '#b45309', background: '#fffbeb', border: '#fde68a' },
  new: { text: '#1d4ed8', background: '#eff6ff', border: '#bfdbfe' },
} as const;

/** Spacing scale in pixels, in steps of 4px. */
export const spacing = {
  xs: '4px',
  sm: '8px',
  md: '16px',
  lg: '24px',
  xl: '32px',
} as const;

export const fonts = {
  body: `system-ui, -apple-system, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif`,
} as const;
