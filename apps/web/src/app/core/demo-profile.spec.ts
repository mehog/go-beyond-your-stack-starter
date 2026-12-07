import { showDemoFeatures } from './demo-profile';
import { Meta, Profile } from '../models/api';

describe('showDemoFeatures', () => {
  const demoProfile: Profile = {
    displayName: 'Demo',
    goalType: 'project',
    goalText: 'x',
    dailyBudgetMinutes: 20,
    isDemo: true,
  };
  const userProfile: Profile = { ...demoProfile, isDemo: false };
  const metaOn: Meta = {
    nav: [],
    graphPicks: [],
    graphSkills: [],
    demoResetEnabled: true,
    aiGoalEnabled: false,
    aiPoweredGraph: false,
    goalTypes: [],
  };
  const metaOff: Meta = { ...metaOn, demoResetEnabled: false };

  it('requires meta flag and demo profile', () => {
    expect(showDemoFeatures(metaOn, demoProfile)).toBe(true);
    expect(showDemoFeatures(metaOn, userProfile)).toBe(false);
    expect(showDemoFeatures(metaOff, demoProfile)).toBe(false);
  });
});