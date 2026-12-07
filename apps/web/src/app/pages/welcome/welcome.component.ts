import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatSelectModule } from '@angular/material/select';
import { AccountService } from '../../core/account.service';
import { ApiClient } from '../../core/api-client.service';
import {
  DEMO_CANONICAL_GOAL_TYPE,
  FIXED_TEMPLATE_HINT,
  ONBOARDING_PROJECT_ONLY_HINT,
} from '../../core/demo-goal';
import { MetaService } from '../../core/meta.service';
import { GoalValidation, GraphClaimDTO, GraphDraft, ProfileUpdate } from '../../models/api';

const QUIZ_STEPS_LEGACY = 6;
const QUIZ_STEPS_AI = 7;

interface ClaimedSkill {
  name: string;
  level: string;
  years: number;
}

@Component({
  selector: 'app-welcome',
  standalone: true,
  imports: [
    ReactiveFormsModule,
    RouterLink,
    MatButtonModule,
    MatFormFieldModule,
    MatInputModule,
    MatIconModule,
    MatProgressSpinnerModule,
    MatSelectModule,
  ],
  templateUrl: './welcome.component.html',
  styleUrl: './welcome.component.scss',
})
export class WelcomeComponent implements OnInit {
  private readonly fb = inject(FormBuilder);
  private readonly api = inject(ApiClient);
  private readonly account = inject(AccountService);
  private readonly router = inject(Router);

  readonly step = signal(0);
  readonly submitting = signal(false);
  readonly registerError = signal('');

  readonly graphDraft = signal<GraphDraft | null>(null);
  readonly graphSuggestLoading = signal(false);
  readonly graphSuggestError = signal('');
  readonly claimedSkills = signal<ClaimedSkill[]>([]);
  readonly pendingProfileId = signal<number | null>(null);

  /** Result of the last goal check (AI graph mode only). */
  readonly goalCheck = signal<GoalValidation | null>(null);
  readonly goalChecking = signal(false);
  readonly goalCheckError = signal('');
  /** Text the user already saw a "vague" hint for; a second Continue accepts it. */
  private vagueAcknowledgedFor = '';

  readonly freeSkillName = this.fb.nonNullable.control('');
  readonly freeSkillLevel = this.fb.nonNullable.control('working');
  readonly freeSkillYears = this.fb.nonNullable.control(1, [
    Validators.required,
    Validators.min(0),
    Validators.max(60),
  ]);

  readonly nameForm = this.fb.nonNullable.group({
    displayName: ['', Validators.required],
  });

  readonly goalTextForm = this.fb.nonNullable.group({
    goalText: ['', Validators.required],
  });

  readonly budgetForm = this.fb.nonNullable.group({
    dailyBudgetMinutes: [
      20,
      [Validators.required, Validators.min(1), Validators.max(480)],
    ],
  });

  readonly emailForm = this.fb.nonNullable.group({
    email: ['', [Validators.required, Validators.email]],
  });

  readonly levelOptions = [
    { value: 'none', label: 'None' },
    { value: 'learning', label: 'Learning' },
    { value: 'working', label: 'Working' },
    { value: 'strong', label: 'Strong' },
  ];

  goalType = '';

  constructor(readonly meta: MetaService) {}

  readonly quizStepCount = computed(() =>
    this.aiPoweredGraph() ? QUIZ_STEPS_AI : QUIZ_STEPS_LEGACY,
  );

  readonly quizSegments = computed(() =>
    Array.from({ length: this.quizStepCount() }, (_, i) => i),
  );

  ngOnInit(): void {
    void this.meta.init();
  }

  progressIndex(): number {
    const s = this.step();
    const max = this.quizStepCount();
    if (s <= 0 || s > max) {
      return 0;
    }
    return s - 1;
  }

  start(): void {
    this.step.set(1);
  }

  back(): void {
    const s = this.step();
    if (s <= 1) {
      this.step.set(0);
      return;
    }
    this.step.set(s - 1);
  }

  continueName(): void {
    if (this.nameForm.invalid) {
      return;
    }
    if (!this.onboardingGoalUnlocked()) {
      this.goalType = DEMO_CANONICAL_GOAL_TYPE;
    }
    this.step.set(2);
  }

  pickGoalType(value: string): void {
    if (!this.onboardingGoalUnlocked() && value !== DEMO_CANONICAL_GOAL_TYPE) {
      return;
    }
    this.goalType = value;
    this.clearGoalCheck();
    this.step.set(3);
  }

  goalTypeSelectable(value: string): boolean {
    if (this.onboardingGoalUnlocked()) {
      return true;
    }
    return value === DEMO_CANONICAL_GOAL_TYPE;
  }

  readonly fixedTemplateHint = FIXED_TEMPLATE_HINT;
  readonly onboardingProjectOnlyHint = ONBOARDING_PROJECT_ONLY_HINT;

  continueInterstitial(): void {
    this.syncGoalTextField();
    this.step.set(4);
  }

  aiGoalEnabled(): boolean {
    return this.meta.meta()?.aiGoalEnabled ?? false;
  }

  aiPoweredGraph(): boolean {
    return this.meta.meta()?.aiPoweredGraph ?? false;
  }

  onboardingGoalUnlocked(): boolean {
    return this.aiGoalEnabled() || this.aiPoweredGraph();
  }

  syncGoalTextField(): void {
    const control = this.goalTextForm.controls.goalText;
    if (this.onboardingGoalUnlocked()) {
      control.enable();
      return;
    }
    const text = this.defaultGoalTextFor(this.goalType);
    if (text) {
      control.setValue(text);
    }
    control.disable();
  }

  defaultGoalTextFor(goalType: string): string {
    const gt = this.meta.meta()?.goalTypes?.find((g) => g.value === goalType);
    return gt?.defaultGoalText ?? '';
  }

  continueGoalText(): void {
    if (this.goalTextForm.invalid || this.goalChecking()) {
      return;
    }
    if (this.aiPoweredGraph()) {
      void this.checkGoalThenContinue();
      return;
    }
    this.step.set(5);
  }

  /** Validates goal text on the server; only a valid goal moves on to skill suggestions. */
  async checkGoalThenContinue(): Promise<void> {
    const goalText = this.goalTextForm.getRawValue().goalText.trim();
    this.goalChecking.set(true);
    this.goalCheckError.set('');
    try {
      const res = await this.api.validateGoal({ goalType: this.goalType, goalText });
      this.goalCheck.set(res);
      if (!res.valid) {
        return;
      }
      if (res.status === 'vague' && this.vagueAcknowledgedFor !== goalText) {
        this.vagueAcknowledgedFor = goalText;
        return;
      }
      this.goalCheck.set(null);
      this.step.set(5);
      void this.loadGraphSuggest();
    } catch (e: unknown) {
      this.goalCheck.set(null);
      this.goalCheckError.set((e as Error).message || 'Could not check your goal. Please try again.');
    } finally {
      this.goalChecking.set(false);
    }
  }

  /** Accepts the goal type the checker detected and re-checks the same text. */
  switchGoalType(value: string): void {
    this.goalType = value;
    this.goalCheck.set(null);
    void this.checkGoalThenContinue();
  }

  clearGoalCheck(): void {
    if (this.goalCheck() || this.goalCheckError()) {
      this.goalCheck.set(null);
      this.goalCheckError.set('');
    }
  }

  goalTypeLabelFor(value: string | undefined): string {
    const gt = this.meta.meta()?.goalTypes?.find((g) => g.value === value);
    return gt?.label ?? value ?? '';
  }

  continueSkills(): void {
    if (!this.graphDraft()) {
      return;
    }
    this.step.set(6);
  }

  continueBudget(): void {
    if (this.budgetForm.invalid) {
      return;
    }
    this.step.set(this.aiPoweredGraph() ? 7 : 6);
  }

  async loadGraphSuggest(): Promise<void> {
    this.graphSuggestLoading.set(true);
    this.graphSuggestError.set('');
    this.graphDraft.set(null);
    try {
      const draft = await this.api.suggestGraph({
        goalType: this.goalType,
        goalText: this.goalTextForm.getRawValue().goalText.trim(),
      });
      this.graphDraft.set(draft);
    } catch (e: unknown) {
      const err = e as Error;
      this.graphSuggestError.set(err.message || 'Could not suggest skills');
    } finally {
      this.graphSuggestLoading.set(false);
    }
  }

  isClaimed(name: string): boolean {
    const norm = name.trim().toLowerCase();
    return this.claimedSkills().some((c) => c.name.trim().toLowerCase() === norm);
  }

  toggleSuggestion(name: string): void {
    if (this.isClaimed(name)) {
      const norm = name.trim().toLowerCase();
      this.claimedSkills.update((list) =>
        list.filter((c) => c.name.trim().toLowerCase() !== norm),
      );
      return;
    }
    this.claimedSkills.update((list) => [
      ...list,
      { name, level: 'working', years: 1 },
    ]);
  }

  updateClaim(name: string, level: string, years: number): void {
    const norm = name.trim().toLowerCase();
    this.claimedSkills.update((list) =>
      list.map((c) =>
        c.name.trim().toLowerCase() === norm ? { name: c.name, level, years } : c,
      ),
    );
  }

  addFreeSkill(): void {
    const name = this.freeSkillName.value.trim();
    if (!name) {
      return;
    }
    const norm = name.toLowerCase();
    if (this.isClaimed(name)) {
      this.updateClaim(name, this.freeSkillLevel.value, this.freeSkillYears.value);
      return;
    }
    this.claimedSkills.update((list) => [
      ...list,
      {
        name,
        level: this.freeSkillLevel.value,
        years: this.freeSkillYears.value,
      },
    ]);
    this.freeSkillName.setValue('');
  }

  useDemoAccount(): void {
    if (this.submitting()) {
      return;
    }
    this.registerError.set('');
    this.submitting.set(true);
    this.api
      .authDemo()
      .then((res) => {
        this.account.save({ email: res.email, profileId: res.profileId });
        return this.router.navigate(['/']);
      })
      .catch((e: Error) => this.registerError.set(e.message || 'Demo login failed'))
      .finally(() => this.submitting.set(false));
  }

  finish(): void {
    if (this.emailForm.invalid || this.submitting()) {
      return;
    }
    this.registerError.set('');
    this.submitting.set(true);
    const email = this.emailForm.controls.email.value.trim();
    const profile: ProfileUpdate = {
      displayName: this.nameForm.controls.displayName.value.trim(),
      goalType: this.goalType,
      goalText: this.goalTextForm.getRawValue().goalText.trim(),
      dailyBudgetMinutes: this.budgetForm.controls.dailyBudgetMinutes.value,
      applyGoalTemplate: !this.aiPoweredGraph(),
    };
    const finishWithProfile = async (profileId: number) => {
      // AI graph first: it marks the profile as AI-graph, so the profile save below
      // keeps the user's (already validated) goal text instead of the template sentence.
      if (this.aiPoweredGraph()) {
        const draft = this.graphDraft();
        if (!draft) {
          throw new Error('Skill graph draft missing');
        }
        const claims: GraphClaimDTO[] = this.claimedSkills().map((c) => ({
          name: c.name,
          level: c.level,
          years: c.years,
        }));
        await this.api.commitGraph(
          {
            skills: draft.skills,
            prerequisites: draft.prerequisites,
            claims,
          },
          profileId,
        );
      }
      await this.api.updateProfile(profile, profileId);
      this.account.save({ email, profileId });
      await this.router.navigate(['/']);
    };

    const existingId = this.pendingProfileId();
    if (existingId) {
      finishWithProfile(existingId)
        .catch((e: Error) => this.registerError.set(e.message || 'Registration failed'))
        .finally(() => this.submitting.set(false));
      return;
    }

    this.api
      .authRegister(email)
      .then((res) => {
        this.pendingProfileId.set(res.profileId);
        return finishWithProfile(res.profileId);
      })
      .catch((e: Error & { httpStatus?: number }) => {
        if (e.httpStatus === 409) {
          this.registerError.set(
            'This email is already registered. Log in instead, or use a different address.',
          );
          return;
        }
        this.registerError.set(e.message || 'Registration failed');
      })
      .finally(() => this.submitting.set(false));
  }

  goalLabel(): string {
    const gt = this.meta.meta()?.goalTypes?.find((g) => g.value === this.goalType);
    return gt?.label ?? this.goalType;
  }

  goalPlaceholder(): string {
    switch (this.goalType) {
      case 'role':
        return 'e.g. Staff backend engineer on a product API team';
      case 'new_stack':
        return 'e.g. Add GraphQL and Kubernetes outside my Laravel comfort zone';
      case 'project':
      default:
        return 'e.g. Ship a Go HTTP API for my side project';
    }
  }
}