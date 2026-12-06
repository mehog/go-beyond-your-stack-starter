import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideNoopAnimations } from '@angular/platform-browser/animations';
import { provideRouter } from '@angular/router';
import { provideHttpClient } from '@angular/common/http';
import { normalizeDashboard } from '../../core/advisor-proposal';
import { ApiClient } from '../../core/api-client.service';
import { DashboardService } from '../../core/dashboard.service';
import { MetaService } from '../../core/meta.service';
import { Dashboard } from '../../models/api';
import { AdvisorComponent } from './advisor.component';

const fixtureDashboard = (): Dashboard =>
  normalizeDashboard({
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
      bridge_notes: 'Bridge notes for the judge.',
      proposals: [
        {
          type: 'reorder',
          graph_id: 88,
          after_graph_id: 521,
          rationale: 'Sequence Playwright before Kubernetes.',
        },
      ],
      title: 'Move Kubernetes to after Playwright',
      before: ['GraphQL', 'Kubernetes', 'Playwright'],
      after: ['GraphQL', 'Playwright', 'Kubernetes'],
    },
  });

describe('AdvisorComponent', () => {
  beforeEach(async () => {
    const dashData = signal<Dashboard | null>(fixtureDashboard());
    await TestBed.configureTestingModule({
      imports: [AdvisorComponent],
      providers: [
        provideNoopAnimations(),
        provideRouter([]),
        provideHttpClient(),
        {
          provide: DashboardService,
          useValue: {
            data: dashData,
            loading: signal(false),
            refresh: () => Promise.resolve(dashData()),
          },
        },
        { provide: MetaService, useValue: { meta: signal(null) } },
        {
          provide: ApiClient,
          useValue: {
            rejectAdvisor: () => Promise.resolve(),
            acceptAdvisor: () => Promise.resolve(),
          },
        },
      ],
    }).compileComponents();
  });

  it('renders actionable proposal title, bridge notes, and path columns', () => {
    const fixture = TestBed.createComponent(AdvisorComponent);
    fixture.detectChanges();
    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('Move Kubernetes to after Playwright');
    expect(text).toContain('Bridge notes for the judge.');
    expect(text).toContain('Current order');
    expect(text).toContain('Proposed order');
    expect(text).toContain('GraphQL');
    expect(text).toContain('Apply change');
  });
});