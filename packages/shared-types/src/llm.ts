export type LlmContextType = 'diff' | 'cost_snapshot' | 'policy_eval';

export interface Explanation {
  id: string;
  contextType: LlmContextType;
  contextId: string;
  generatedBy: string;
  explanationText: string;
  suggestionText?: string;
  createdAt: string;
}

export interface RequestExplanationDto {
  contextType: LlmContextType;
  contextId: string;
}

export interface ExplanationResponse {
  explanationText: string;
  suggestionText?: string;
}
