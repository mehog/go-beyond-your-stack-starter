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
  demoResetEnabled: boolean;
}

export interface Meta {
  nav: { key: string; label: string; route: string }[];
  graphPicks: { id: number; name: string }[];
  graphSkills: { id: number; name: string }[];
  demoResetEnabled: boolean;
  aiGoalEnabled: boolean;
  goalTypes: {
    value: string;
    label: string;
    description: string;
    defaultGoalText: string;
  }[];
}

export interface ProfileUpdate {
  displayName: string;
  goalType: string;
  goalText: string;
  dailyBudgetMinutes: number;
  /** Set on welcome finish only; applies deterministic goal_requirements for goalType. */
  applyGoalTemplate?: boolean;
}