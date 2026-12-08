import { LISTING_ROUTE } from '../utils/paths';
import { StyledBackLink } from './PathNotFound.styles';

/** Not-found state of the preview and overview pages. */
export const PathNotFound = () => (
  <>
    <p role="alert">We couldn&apos;t find that learning path.</p>
    <StyledBackLink to={LISTING_ROUTE}>← Back to Learning Paths</StyledBackLink>
  </>
);
