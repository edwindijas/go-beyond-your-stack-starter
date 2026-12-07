import { Outlet } from 'react-router';
import { StyledFrame, StyledHeader, StyledMain } from './Shell.styles';

/** App frame: a header and a main area that renders the matched child route. */
export function Shell() {
  return (
    <StyledFrame>
      <StyledHeader>Go beyond your stack</StyledHeader>
      <StyledMain>
        <Outlet />
      </StyledMain>
    </StyledFrame>
  );
}
