import { Link } from 'react-router';
import styled from 'styled-components';

export const StyledLesson = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
  padding: ${({ theme }) => theme.spacing.lg};
  background: ${({ theme }) => theme.colors.background};
  border: 3px solid ${({ theme }) => theme.colors.inverse};
  border-radius: ${({ theme }) => theme.spacing.sm};
`;

export const StyledLessonHeader = styled.div`
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: ${({ theme }) => theme.spacing.sm};
`;

export const StyledLessonTitle = styled.h2`
  margin: 0;
`;

export const StyledLessonText = styled.p`
  margin: 0;
`;

export const StyledLessonMeta = styled.dl`
  display: flex;
  flex-wrap: wrap;
  gap: ${({ theme }) => theme.spacing.md};
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};

  dd {
    margin: 0;
    color: ${({ theme }) => theme.colors.text};
  }
`;

export const StyledCompletedBadge = styled.span`
  padding: ${({ theme }) => `${theme.spacing.xs} ${theme.spacing.sm}`};
  color: ${({ theme }) => theme.status.ignore.text};
  background: ${({ theme }) => theme.status.ignore.background};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
`;

export const StyledSubmitButton = styled.button`
  align-self: flex-start;
  padding: ${({ theme }) => `${theme.spacing.sm} ${theme.spacing.md}`};
  color: ${({ theme }) => theme.colors.background};
  background: ${({ theme }) => theme.colors.inverse};
  border: 0;
  border-radius: ${({ theme }) => theme.spacing.xs};
  cursor: pointer;
`;

export const StyledLessonLink = styled(Link)`
  align-self: flex-start;
  color: ${({ theme }) => theme.colors.text};
  font-weight: 600;
`;
