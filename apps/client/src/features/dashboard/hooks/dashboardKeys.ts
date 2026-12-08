export const dashboardKeys = {
  all: ['dashboard'] as const,
  overview: (timeZone: string) => ['dashboard', 'overview', timeZone] as const,
};
