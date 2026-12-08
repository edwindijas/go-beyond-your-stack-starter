import type { LearningStatus } from '../schemas/skillGapSchemas';
import { StyledStatusBadge, StyledStatusGlyph, type StatusTone } from './StatusBadge.styles';

interface StatusMeta {
  label: string;
  glyph: string;
  tone: StatusTone;
}

export const STATUS_META: Record<LearningStatus, StatusMeta> = {
  new: { label: 'New', glyph: '+', tone: 'new' },
  adapt_and_fill_gaps: { label: 'Adapt and fill gaps', glyph: '↻', tone: 'adapt' },
  ignore: { label: 'Applicable knowledge', glyph: '✓', tone: 'ignore' },
};

interface StatusBadgeProps {
  status: LearningStatus;
}

export const StatusBadge = ({ status }: StatusBadgeProps) => {
  const meta = STATUS_META[status];
  return (
    <StyledStatusBadge $tone={meta.tone} data-status={status}>
      <StyledStatusGlyph aria-hidden="true">{meta.glyph}</StyledStatusGlyph>
      {meta.label}
    </StyledStatusBadge>
  );
};
