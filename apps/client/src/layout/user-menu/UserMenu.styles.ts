import { Link } from 'react-router';
import styled, { css } from 'styled-components';

export const StyledContainer = styled.div`
  position: relative;
`;

export const StyledTrigger = styled.button`
  display: flex;
  align-items: center;
  gap: ${({ theme }) => theme.spacing.sm};
  width: 100%;
  padding: ${({ theme }) => theme.spacing.sm};
  background: transparent;
  color: ${({ theme }) => theme.colors.text};
  font: inherit;
  text-align: left;
  border: 1px solid transparent;
  border-radius: ${({ theme }) => theme.spacing.sm};
  cursor: pointer;

  &:hover,
  &:focus-visible {
    background: ${({ theme }) => theme.colors.background};
    border-color: ${({ theme }) => theme.colors.border};
  }
`;

export const StyledAvatar = styled.span`
  display: inline-flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: ${({ theme }) => theme.spacing.xl};
  height: ${({ theme }) => theme.spacing.xl};
  background: ${({ theme }) => theme.colors.inverse};
  color: ${({ theme }) => theme.colors.background};
  font-size: 0.875rem;
  font-weight: 600;
  border-radius: 50%;
`;

export const StyledName = styled.span`
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 500;
`;

export const StyledChevron = styled.span<{ $open: boolean }>`
  display: inline-flex;
  flex: none;
  color: ${({ theme }) => theme.colors.mutedText};
  transform: ${({ $open }) => ($open ? 'rotate(180deg)' : 'none')};
`;

export const StyledPopover = styled.div`
  position: absolute;
  bottom: calc(100% + ${({ theme }) => theme.spacing.xs});
  left: 0;
  right: 0;
  display: flex;
  flex-direction: column;
  padding: ${({ theme }) => theme.spacing.xs};
  background: ${({ theme }) => theme.colors.background};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};
`;

const itemStyles = css`
  display: block;
  width: 100%;
  padding: ${({ theme }) => `${theme.spacing.sm} ${theme.spacing.md}`};
  background: transparent;
  color: ${({ theme }) => theme.colors.text};
  font: inherit;
  text-align: left;
  text-decoration: none;
  border: 0;
  border-radius: ${({ theme }) => theme.spacing.xs};
  cursor: pointer;

  &:hover,
  &:focus-visible {
    background: ${({ theme }) => theme.colors.surface};
  }

  &:disabled {
    color: ${({ theme }) => theme.colors.mutedText};
    cursor: not-allowed;
  }
`;

export const StyledMenuLink = styled(Link)`
  ${itemStyles}
`;

export const StyledMenuButton = styled.button`
  ${itemStyles}
`;
