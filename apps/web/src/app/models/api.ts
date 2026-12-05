export interface ApiEnvelope<T> {
  data?: T;
  error?: { message: string };
}

export interface Dashboard {
  profile: {
    displayName: string;
    goalText: string;
    goalType: string;
    dailyBudgetMinutes: number;
  };
  gap: PathStep[];
  path: PathStep[];
  planError?: string;
  demoResetEnabled: boolean;
}

export interface PathStep {
  skillKey: string;
  graphSkillId?: number;
  name: string;
  targetLevel: string;
  currentLevel: string;
  minutes: number;
  completed: boolean;
}

/** Inner payload of GET /api/v1/meta (after envelope unwrap). */
export interface Meta {
  nav: { key: string; label: string; route: string }[];
  graphPicks: { id: number; name: string }[];
  demoResetEnabled: boolean;
  goalTypes: { value: string; label: string; description: string }[];
}