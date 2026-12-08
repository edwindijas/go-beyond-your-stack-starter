import styled from 'styled-components';

export { StyledBackLink, StyledStateBlock, StyledStateText } from './TaskOverviewPage.styles';

export const StyledSolvePage = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.lg};
  max-width: 960px;
`;

export const StyledSolveHeader = styled.header`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
`;

export const StyledSolveTitle = styled.h1`
  margin: 0;
`;

export const StyledConcept = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.text};
  font-weight: 600;
`;

export const StyledSection = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
  padding: ${({ theme }) => theme.spacing.lg};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};
  background: ${({ theme }) => theme.colors.surface};
`;

export const StyledSectionTitle = styled.h2`
  margin: 0;
  font-size: 1.1rem;
`;

export const StyledText = styled.p`
  margin: 0;
`;

export const StyledHints = styled.ul`
  margin: 0;
  padding-left: ${({ theme }) => theme.spacing.lg};
`;
