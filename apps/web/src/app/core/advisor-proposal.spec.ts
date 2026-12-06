import { buildProposalView, normalizeDashboard } from './advisor-proposal';
import { Dashboard } from '../models/api';

const sampleDashboard = (): Dashboard => ({
  profile: {
    displayName: 'Meho',
    goalType: 'new_stack',
    goalText: 'Laravel Rust',
    dailyBudgetMinutes: 20,
  },
  profileSkills: [],
  gap: [],
  path: [
    {
      skillKey: 'g:70',
      graphSkillId: 70,
      name: 'GraphQL',
      targetLevel: 'Learning',
      currentLevel: 'None',
      minutes: 120,
      completed: false,
    },
    {
      skillKey: 'g:88',
      graphSkillId: 88,
      name: 'Kubernetes',
      targetLevel: 'Learning',
      currentLevel: 'None',
      minutes: 120,
      completed: false,
    },
    {
      skillKey: 'g:521',
      graphSkillId: 521,
      name: 'Playwright',
      targetLevel: 'Learning',
      currentLevel: 'None',
      minutes: 120,
      completed: false,
    },
  ],
  diff: { added: [], dropped: [], moved: [], retainedComplete: [] },
  totalMinutes: 360,
  remainingMinutes: 360,
  daysEstimate: 18,
  pathProgressPercent: 0,
  proposalId: 31,
  pendingProposal: {
    bridge_notes:
      "To effectively learn Laravel and Rust, it's beneficial to reorder the learning path so that Kubernetes is prioritized above GraphQL.",
    proposals: [
      {
        type: 'reorder',
        graph_id: 88,
        after_graph_id: 521,
        rationale: 'Reordering to move Kubernetes after Playwright helps sequence the learning process.',
      },
    ],
    title: 'Move Kubernetes to after Playwright',
    before: ['GraphQL', 'Kubernetes', 'Playwright'],
    after: ['GraphQL', 'Playwright', 'Kubernetes'],
    pathKeys: ['g:70', 'g:88', 'g:521'],
  },
});

describe('advisor-proposal', () => {
  it('normalizes null profileSkills to an empty array', () => {
    const raw = { ...sampleDashboard(), profileSkills: null } as unknown as Dashboard;
    const d = normalizeDashboard(raw);
    expect(d.profileSkills).toEqual([]);
  });

  it('builds a view model from a reorder proposal', () => {
    const d = normalizeDashboard(sampleDashboard());
    const view = buildProposalView(d);
    expect(view).not.toBeNull();
    expect(view!.title).toBe('Move Kubernetes to after Playwright');
    expect(view!.bridgeNotes).toContain('Kubernetes');
    expect(view!.showPathPreview).toBe(true);
    expect(view!.before).toEqual(['GraphQL', 'Kubernetes', 'Playwright']);
    expect(view!.after).toEqual(['GraphQL', 'Playwright', 'Kubernetes']);
    expect(view!.movedSkill).toBe('Kubernetes');
    expect(view!.items[0].summary).toBe('Move Kubernetes to after Playwright');
  });
});