import { Meta, Profile } from '../models/api';

/** Server allows demo tooling and the active profile is the seeded demo row. */
export function showDemoFeatures(meta: Meta | null | undefined, profile: Profile | undefined): boolean {
  return !!meta?.demoResetEnabled && !!profile?.isDemo;
}