import type { SkillAnalysis as SkillAnalysisData } from '../schemas/overviewSchemas';
import { AnalysisSection } from './AnalysisSection';
import {
  StyledAllCovered,
  StyledAnalysis,
  StyledAnalysisSubtitle,
  StyledAnalysisTitle,
  StyledSections,
  StyledSummary,
  StyledSummaryCard,
  StyledSummaryLabel,
  StyledSummaryValue,
} from './SkillAnalysis.styles';

export interface SkillAnalysisProps {
  analysis: SkillAnalysisData;
  /** True when the learner's path exists, so task counts and durations are real. */
  started: boolean;
}

/** How the learner's existing skills compare with the skills this path needs. */
export const SkillAnalysis = ({ analysis, started }: SkillAnalysisProps) => (
  <StyledAnalysis aria-labelledby="skill-analysis-title">
    <div>
      <StyledAnalysisTitle id="skill-analysis-title">Your Skill Analysis</StyledAnalysisTitle>
      <StyledAnalysisSubtitle>
        See how your existing knowledge compares with the skills required for this learning path.
      </StyledAnalysisSubtitle>
    </div>
    <StyledSummary aria-label="Analysis summary">
      <StyledSummaryCard $kind="covered">
        <StyledSummaryValue>{analysis.summary.covered}</StyledSummaryValue>
        <StyledSummaryLabel>Skills already covered</StyledSummaryLabel>
      </StyledSummaryCard>
      <StyledSummaryCard $kind="adapt">
        <StyledSummaryValue>{analysis.summary.adapt}</StyledSummaryValue>
        <StyledSummaryLabel>Skills requiring adaptation</StyledSummaryLabel>
      </StyledSummaryCard>
      <StyledSummaryCard $kind="new">
        <StyledSummaryValue>{analysis.summary.new}</StyledSummaryValue>
        <StyledSummaryLabel>New skills to learn</StyledSummaryLabel>
      </StyledSummaryCard>
    </StyledSummary>
    {analysis.complete && (
      <StyledAllCovered role="status">
        Your existing skills already cover everything in this path. No learning tasks are required.
      </StyledAllCovered>
    )}
    <StyledSections>
      <AnalysisSection
        kind="covered"
        title="Already covered"
        hint="You know these well enough. They create no tasks."
        emptyText="None of this path's skills are covered by your existing skills yet."
        items={analysis.covered}
        started={started}
      />
      <AnalysisSection
        kind="adapt"
        title="Skills to adapt"
        hint="You know the idea. Learn how this technology does it. Tasks take half the time."
        emptyText="No skills need adapting."
        items={analysis.adapt}
        started={started}
      />
      <AnalysisSection
        kind="new"
        title="New skills to learn"
        hint="No transferable knowledge was found. Tasks keep their full duration."
        emptyText="There are no new skills to learn."
        items={analysis.new}
        started={started}
      />
    </StyledSections>
  </StyledAnalysis>
);
