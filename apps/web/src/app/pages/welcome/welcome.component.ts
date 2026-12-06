import { Component, OnInit, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { AccountService } from '../../core/account.service';
import { ApiClient } from '../../core/api-client.service';
import {
  DEMO_CANONICAL_GOAL_TYPE,
  FIXED_TEMPLATE_HINT,
  ONBOARDING_PROJECT_ONLY_HINT,
  demoAccountLocalProfile,
} from '../../core/demo-goal';
import { MetaService } from '../../core/meta.service';
import { ProfileUpdate } from '../../models/api';

/** 0 landing; 1–6 quiz */
const QUIZ_STEPS = 6;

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

  goalType = '';

  constructor(readonly meta: MetaService) {}

  ngOnInit(): void {
    void this.meta.init();
  }

  readonly quizSegments = Array.from({ length: QUIZ_STEPS }, (_, i) => i);

  progressIndex(): number {
    const s = this.step();
    if (s <= 0 || s > QUIZ_STEPS) {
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
    if (!this.aiGoalEnabled()) {
      this.goalType = DEMO_CANONICAL_GOAL_TYPE;
    }
    this.step.set(2);
  }

  pickGoalType(value: string): void {
    if (!this.aiGoalEnabled() && value !== DEMO_CANONICAL_GOAL_TYPE) {
      return;
    }
    this.goalType = value;
    this.step.set(3);
  }

  goalTypeSelectable(value: string): boolean {
    if (this.aiGoalEnabled()) {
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

  syncGoalTextField(): void {
    const control = this.goalTextForm.controls.goalText;
    if (this.aiGoalEnabled()) {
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
    if (this.goalTextForm.invalid) {
      return;
    }
    this.step.set(5);
  }

  continueBudget(): void {
    if (this.budgetForm.invalid) {
      return;
    }
    this.step.set(6);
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
        this.account.save(
          demoAccountLocalProfile(res.email, this.meta.meta()?.goalTypes),
        );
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
      applyGoalTemplate: true,
    };
    this.api
      .authRegister(email)
      .then(() => this.api.updateProfile(profile))
      .then(() => {
        this.account.save({ email, ...profile });
        return this.router.navigate(['/']);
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