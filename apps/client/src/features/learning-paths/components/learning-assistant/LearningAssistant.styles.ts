import styled from 'styled-components';

/** Fills the panel its parent gives it. The list scrolls and the input stays at the bottom. */
export const StyledAssistant = styled.section`
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  background: ${({ theme }) => theme.colors.background};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};
  overflow: hidden;
`;
