import type { Preview } from '@storybook/react-vite';
import { MemoryRouter } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { GlobalStyle, theme } from '../src/theme';

const preview: Preview = {
  decorators: [
    (Story) => (
      <ThemeProvider theme={theme}>
        <GlobalStyle />
        <MemoryRouter>
          <Story />
        </MemoryRouter>
      </ThemeProvider>
    ),
  ],
};

export default preview;
