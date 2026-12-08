import { Link } from 'react-router';
import styled from 'styled-components';

export const StyledLessonHeader = styled.header`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
`;

export const StyledBackLink = styled(Link)`
  align-self: flex-start;
  color: ${({ theme }) => theme.colors.text};
  font-weight: 600;
`;

export const StyledBreadcrumb = styled.ol`
  display: flex;
  flex-wrap: wrap;
  gap: ${({ theme }) => theme.spacing.xs};
  margin: 0;
  padding: 0;
  list-style: none;
  color: ${({ theme }) => theme.colors.mutedText};

  & > li:not(:last-child)::after {
    content: '>';
    margin-left: ${({ theme }) => theme.spacing.xs};
  }
`;

export const StyledConceptName = styled.h1`
  margin: 0;
  overflow-wrap: anywhere;
`;

export const StyledDescription = styled.p`
  margin: 0;
`;

export const StyledMeta = styled.ul`
  display: flex;
  flex-wrap: wrap;
  gap: ${({ theme }) => theme.spacing.md};
  margin: 0;
  padding: 0;
  list-style: none;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledCompletedIndicator = styled.p`
  align-self: flex-start;
  margin: 0;
  color: ${({ theme }) => theme.colors.success};
  font-weight: 700;
`;
