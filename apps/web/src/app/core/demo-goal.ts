import { LocalAccount } from './account.service';
import { Meta } from '../models/api';

export const DEMO_ACCOUNT_EMAIL = 'demo@demo.com';

export const DEMO_CANONICAL_GOAL_TYPE = 'project';

export const DEMO_CANONICAL_GOAL_TEXT_FALLBACK = 'Build a production-ready Go HTTP API';

export const DEMO_SEED_DISPLAY_NAME = 'Demo Developer';

export const DEMO_SEED_DAILY_MINUTES = 20;

export function isDemoEmail(email: string): boolean {
  return email.trim().toLowerCase() === DEMO_ACCOUNT_EMAIL;
}

export function canonicalProjectGoalText(
  goalTypes: Meta['goalTypes'] | undefined,
): string {
  const fromMeta = goalTypes?.find((g) => g.value === DEMO_CANONICAL_GOAL_TYPE)
    ?.defaultGoalText;
  return fromMeta?.trim() ? fromMeta : DEMO_CANONICAL_GOAL_TEXT_FALLBACK;
}

/** LocalStorage profile for demo login — matches seeded SQLite demo for richest gap/path data. */
export function demoAccountLocalProfile(
  email: string,
  goalTypes: Meta['goalTypes'] | undefined,
): LocalAccount {
  return {
    email,
    goalType: DEMO_CANONICAL_GOAL_TYPE,
    goalText: canonicalProjectGoalText(goalTypes),
    displayName: DEMO_SEED_DISPLAY_NAME,
    dailyBudgetMinutes: DEMO_SEED_DAILY_MINUTES,
  };
}

export const FIXED_TEMPLATE_HINT =
  'AI mode is not available. This goal uses a fixed skill template.';

export const ONBOARDING_PROJECT_ONLY_HINT =
  'AI mode is not available. Onboarding uses the Project goal and fixed skill template for the fullest demo.';