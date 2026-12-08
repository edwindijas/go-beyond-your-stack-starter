import { useEffect } from 'react';
import { Outlet, useLocation } from 'react-router';
import { isItemActive, settingsNavigation } from './navigation';
import {
  StyledContent,
  StyledGroup,
  StyledGroupLabel,
  StyledLink,
  StyledList,
  StyledNav,
  StyledSettings,
} from './SettingsLayout.styles';

/**
 * Frame for the settings pages: a section menu beside (or, on narrow screens,
 * above) the active page, which renders through `<Outlet />`.
 */
export const SettingsLayout = () => {
  const { pathname, hash } = useLocation();

  // Single-page navigation does not scroll to fragments by itself.
  useEffect(() => {
    if (!hash) return;
    document.getElementById(hash.slice(1))?.scrollIntoView?.({ block: 'start' });
  }, [pathname, hash]);

  return (
    <StyledSettings>
      <StyledNav aria-label="Settings">
        {settingsNavigation.map((group) => (
          <StyledGroup key={group.label} role="group" aria-label={group.label}>
            <StyledGroupLabel aria-hidden="true">{group.label}</StyledGroupLabel>
            <StyledList>
              {group.items.map((item) => {
                const active = isItemActive(item, pathname, hash);
                const Icon = item.icon;
                return (
                  <li key={item.to}>
                    <StyledLink
                      to={item.to}
                      $active={active}
                      aria-current={active ? 'page' : undefined}
                    >
                      <Icon />
                      {item.label}
                    </StyledLink>
                  </li>
                );
              })}
            </StyledList>
          </StyledGroup>
        ))}
      </StyledNav>
      <StyledContent>
        <Outlet />
      </StyledContent>
    </StyledSettings>
  );
};
