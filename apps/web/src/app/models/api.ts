export interface ApiEnvelope<T> {
  data?: T;
  error?: { message: string };
}

export interface Profile {
  id?: number;
  displayName: string;
  goalType: string;
  goalText: string;
  dailyBudgetMinutes: number;
  isDemo?: boolean;
  useAiGraph?: boolean;
}

export interface SkillRow {
  skillKey?: string;
  graphSkillId?: number;
  name: string;
  level: string;
  years: number;
}

export interface ProfileSkillUpdate {
  graphSkillId?: number;
  customSkillName?: string;
  level: string;
  years: number;
}

export interface PathStep {
  skillKey: string;
  graphSkillId?: number;
  name: string;
  task?: string;
  targetLevel: string;
  currentLevel: string;
  minutes: number;
  completed: boolean;
  prerequisites?: string[];
  canSkip?: boolean;
  skipBlockedReason?: string;
}

export interface Lesson {
  id: number;
  ordinal: number;
  title: string;
  summary: string;
  bodyMarkdown: string;
  estMinutes: number;
}

export interface KnowledgeCheckSummary {
  id: number;
  lessonId: number;
  kind: 'quiz' | 'flashcards';
  createdAt: string;
  attempts: number;
  lastScore?: number;
  lastTotal?: number;
  bestScore?: number;
}

export interface KnowledgeCheck extends KnowledgeCheckSummary {
  html: string;
}

export interface LessonSet {
  status: 'generating' | 'ready' | 'failed';
  error?: string;
  model?: string;
  updatedAt: string;
}

export interface LearnData {
  step: PathStep;
  goalText: string;
  lessonSet: LessonSet | null;
  lessons: Lesson[];
}

export interface PathDiff {
  added: string[];
  dropped: string[];
  moved: string[];
  retainedComplete: string[];
}

export interface AdvisorProposal {
  type: string;
  graph_id?: number;
  after_graph_id?: number;
  rationale: string;
}

export interface PendingProposal {
  bridge_notes: string;
  proposals: AdvisorProposal[];
  title?: string;
  before?: string[];
  after?: string[];
  pathKeys?: string[];
}

export interface AdvisorRequestResult {
  status: string;
  info?: PendingProposal;
}

export interface Dashboard {
  profile: Profile;
  profileSkills: SkillRow[];
  gap: PathStep[];
  atTarget?: PathStep[];
  waivedSkills?: PathStep[];
  path: PathStep[];
  nextStep?: PathStep | null;
  diff: PathDiff;
  planHistory?: string[];
  totalMinutes: number;
  remainingMinutes: number;
  daysEstimate: number;
  pathProgressPercent: number;
  planError?: string;
  pendingProposal?: PendingProposal | null;
  proposalId?: number;
}

export interface Meta {
  nav: { key: string; label: string; route: string }[];
  graphPicks: { id: number; name: string }[];
  graphSkills: { id: number; name: string }[];
  demoResetEnabled: boolean;
  aiGoalEnabled: boolean;
  aiPoweredGraph: boolean;
  goalTypes: {
    value: string;
    label: string;
    description: string;
    defaultGoalText: string;
  }[];
}

export interface GraphSuggestInput {
  goalType: string;
  goalText: string;
}

export interface GoalValidation {
  valid: boolean;
  status: 'ok' | 'vague' | 'rejected' | 'mismatch';
  reason?: string;
  message: string;
  detectedGoalType?: string;
  suggestedGoalType?: string;
  source: 'rules' | 'decisions' | 'cache';
}

export interface GraphSkillDTO {
  name: string;
  targetLevel: string;
}

export interface GraphEdgeDTO {
  before: string;
  after: string;
}

export interface GraphDraft {
  skills: GraphSkillDTO[];
  prerequisites: GraphEdgeDTO[];
  suggestions: string[];
}

export interface GraphClaimDTO {
  name: string;
  level: string;
  years: number;
}

export interface GraphCommitBody {
  skills: GraphSkillDTO[];
  prerequisites: GraphEdgeDTO[];
  claims: GraphClaimDTO[];
}

export interface ProfileUpdate {
  displayName: string;
  goalType: string;
  goalText: string;
  dailyBudgetMinutes: number;
  /** Set on welcome finish only; applies deterministic goal_requirements for goalType. */
  applyGoalTemplate?: boolean;
}