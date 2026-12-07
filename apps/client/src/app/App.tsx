import { RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { GlobalStyle, theme } from '@/theme';
import { createAppRouter } from './router';

const router = createAppRouter();

export function App() {
  return (
    <ThemeProvider theme={theme}>
      <GlobalStyle />
      <RouterProvider router={router} />
    </ThemeProvider>
  );
}
