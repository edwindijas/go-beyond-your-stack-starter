import { Link } from 'react-router';
import styled from 'styled-components';

export const StyledPanel = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledQuestion = styled.h2`
  margin: 0;
  font-size: 18px;
  color: ${({ theme }) => theme.colors.text};
`;

export const StyledOptions = styled.fieldset`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
  margin: 0;
  padding: 0;
  border: 0;
  min-inline-size: 0;
`;

export const StyledOption = styled.label<{ $selected: boolean; $disabled: boolean }>`
  display: flex;
  align-items: flex-start;
  gap: ${({ theme }) => theme.spacing.sm};
  padding: ${({ theme }) => theme.spacing.md};
  background: ${({ theme }) => theme.colors.surface};
  border: 1px solid
    ${({ theme, $selected }) => ($selected ? theme.colors.inverse : theme.colors.border)};
  border-radius: ${({ theme }) => theme.spacing.xs};
  cursor: ${({ $disabled }) => ($disabled ? 'not-allowed' : 'pointer')};
  opacity: ${({ $disabled }) => ($disabled ? 0.7 : 1)};
`;

export const StyledCode = styled.pre`
  margin: 0;
  overflow-x: auto;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 14px;
  color: ${({ theme }) => theme.colors.text};
`;

export const StyledActions = styled.div`
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledButton = styled.button`
  padding: ${({ theme }) => theme.spacing.sm} ${({ theme }) => theme.spacing.md};
  font: inherit;
  font-weight: 600;
  color: ${({ theme }) => theme.colors.background};
  background: ${({ theme }) => theme.colors.inverse};
  border: 0;
  border-radius: ${({ theme }) => theme.spacing.xs};
  cursor: pointer;
  &:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
`;

export const StyledSecondaryButton = styled(StyledButton)`
  color: ${({ theme }) => theme.colors.text};
  background: ${({ theme }) => theme.colors.background};
  border: 1px solid ${({ theme }) => theme.colors.border};
`;

export const StyledLoading = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledError = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.danger};
`;

export const StyledFeedback = styled.div<{ $correct: boolean }>`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
  padding: ${({ theme }) => theme.spacing.md};
  border: 1px solid
    ${({ theme, $correct }) => ($correct ? theme.colors.success : theme.colors.danger)};
  border-radius: ${({ theme }) => theme.spacing.xs};
`;

export const StyledVerdict = styled.p<{ $correct: boolean }>`
  margin: 0;
  font-weight: 700;
  color: ${({ theme, $correct }) => ($correct ? theme.colors.success : theme.colors.danger)};
`;

export const StyledExplanation = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.text};
`;

export const StyledNextLink = styled(Link)`
  font-weight: 600;
  color: ${({ theme }) => theme.colors.text};
`;
