import { Link } from 'react-router';
import styled from 'styled-components';

export const StyledPage = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.lg};
  max-width: 960px;
`;

export const StyledBackLink = styled(Link)`
  align-self: flex-start;
  color: ${({ theme }) => theme.colors.text};
  font-weight: 600;
`;

/** Single column on narrow viewports, two columns from 768px. */
export const StyledColumns = styled.div`
  display: grid;
  grid-template-columns: 1fr;
  gap: ${({ theme }) => theme.spacing.lg};
  @media (min-width: 768px) {
    grid-template-columns: 1fr 1fr;
    align-items: start;
  }
`;

export const StyledStack = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.lg};
  min-width: 0;
`;

export const StyledNotice = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledConfirmation = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.success};
  font-weight: 600;
`;

export const StyledInlineError = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.danger};
`;
