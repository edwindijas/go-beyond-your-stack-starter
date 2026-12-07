import { useId, useRef, useState, type KeyboardEvent } from 'react';
import { ChevronIcon } from '../icons';
import { menuLinks } from './menuItems';
import {
  StyledAvatar,
  StyledChevron,
  StyledContainer,
  StyledMenuButton,
  StyledMenuLink,
  StyledName,
  StyledPopover,
  StyledTrigger,
} from './UserMenu.styles';
import { useDismiss } from './useDismiss';

export interface UserMenuProps {
  name: string;
  initials: string;
  onLogout: () => void;
  logoutPending?: boolean;
  onNavigate?: () => void;
}

export const UserMenu = ({
  name,
  initials,
  onLogout,
  logoutPending = false,
  onNavigate,
}: UserMenuProps) => {
  const [open, setOpen] = useState(false);
  const containerRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const popoverId = useId();

  const close = () => setOpen(false);
  useDismiss(containerRef, open, close);

  const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (event.key === 'Escape' && open) {
      event.stopPropagation();
      close();
      triggerRef.current?.focus();
    }
  };

  const select = () => {
    close();
    onNavigate?.();
  };

  return (
    <StyledContainer ref={containerRef} onKeyDown={handleKeyDown}>
      <StyledTrigger
        ref={triggerRef}
        type="button"
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={popoverId}
        onClick={() => setOpen((value) => !value)}
      >
        <StyledAvatar aria-hidden="true">{initials}</StyledAvatar>
        <StyledName>{name}</StyledName>
        <StyledChevron $open={open}>
          <ChevronIcon />
        </StyledChevron>
      </StyledTrigger>
      {open && (
        <StyledPopover id={popoverId} role="menu">
          {menuLinks.map((item) => (
            <StyledMenuLink key={item.to} to={item.to} role="menuitem" onClick={select}>
              {item.label}
            </StyledMenuLink>
          ))}
          <StyledMenuButton
            type="button"
            role="menuitem"
            disabled={logoutPending}
            onClick={() => {
              select();
              onLogout();
            }}
          >
            Logout
          </StyledMenuButton>
        </StyledPopover>
      )}
    </StyledContainer>
  );
};
