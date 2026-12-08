import type { PathStatus } from '../schemas/dashboardSchemas';
import { statusLabel } from '../utils/format';
import { StyledStatusBadge } from './StatusBadge.styles';

export interface StatusBadgeProps {
  status: PathStatus;
}

export const StatusBadge = ({ status }: StatusBadgeProps) => (
  <StyledStatusBadge $status={status}>{statusLabel[status]}</StyledStatusBadge>
);
