import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { FormBuilder, FormControl, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatAutocompleteModule } from '@angular/material/autocomplete';
import { MatCardModule } from '@angular/material/card';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import { MatButtonModule } from '@angular/material/button';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatSnackBar } from '@angular/material/snack-bar';
import { AccountService } from '../../core/account.service';
import { ApiClient } from '../../core/api-client.service';
import { DashboardService } from '../../core/dashboard.service';
import { MetaService } from '../../core/meta.service';
import { SkillRow } from '../../models/api';
import { PlanErrorComponent } from '../../shared/plan-error.component';

const LEVEL_OPTIONS = [
  { value: 'none', label: 'None' },
  { value: 'learning', label: 'Learning' },
  { value: 'working', label: 'Working' },
  { value: 'strong', label: 'Strong' },
] as const;

@Component({
  selector: 'app-profile',
  standalone: true,
  imports: [
    ReactiveFormsModule,
    MatAutocompleteModule,
    MatCardModule,
    MatFormFieldModule,
    MatInputModule,
    MatSelectModule,
    MatButtonModule,
    MatProgressSpinnerModule,
    PlanErrorComponent,
  ],
  templateUrl: './profile.component.html',
  styleUrl: './profile.component.scss',
})
export class ProfileComponent implements OnInit {
  private readonly fb = inject(FormBuilder);
  private readonly api = inject(ApiClient);
  private readonly snackBar = inject(MatSnackBar);
  private readonly account = inject(AccountService);

  readonly levelOptions = LEVEL_OPTIONS;
  readonly savingSkillId = signal<number | null>(null);
  readonly addSkillSearch = new FormControl('', { nonNullable: true });
  readonly addSkillSearchText = signal('');

  readonly form = this.fb.nonNullable.group({
    displayName: ['', Validators.required],
    goalType: ['project', Validators.required],
    goalText: ['', Validators.required],
    dailyBudgetMinutes: [20, [Validators.required, Validators.min(5)]],
  });

  readonly profileGraphIds = computed(() => {
    const d = this.dashboard.data();
    const ids = new Set<number>();
    if (!d) {
      return ids;
    }
    for (const sk of d.profileSkills) {
      if (sk.graphSkillId) {
        ids.add(sk.graphSkillId);
      }
    }
    return ids;
  });

  readonly addableSkills = computed(() => {
    const have = this.profileGraphIds();
    const q = this.addSkillSearchText().trim().toLowerCase();
    const skills = this.meta.meta()?.graphSkills ?? [];
    const out: { id: number; name: string }[] = [];
    for (const sk of skills) {
      if (have.has(sk.id)) {
        continue;
      }
      if (q && !sk.name.toLowerCase().includes(q)) {
        continue;
      }
      out.push(sk);
      if (out.length >= 25) {
        break;
      }
    }
    return out;
  });

  constructor(
    readonly dashboard: DashboardService,
    readonly meta: MetaService,
  ) {}

  ngOnInit(): void {
    void this.meta.init().then(() => this.syncGoalTextField());
    void this.dashboard.refresh().then((d) => {
      if (d) {
        this.form.patchValue(d.profile);
        this.syncGoalTextField();
      }
    });
    this.form.controls.goalType.valueChanges.subscribe(() => this.syncGoalTextField());
    this.addSkillSearch.valueChanges.subscribe((v) => this.addSkillSearchText.set(v));
  }

  aiGoalEnabled(): boolean {
    return this.meta.meta()?.aiGoalEnabled ?? false;
  }

  syncGoalTextField(): void {
    const control = this.form.controls.goalText;
    if (this.aiGoalEnabled()) {
      control.enable({ emitEvent: false });
      return;
    }
    const goalType = this.form.controls.goalType.value;
    const text =
      this.meta.meta()?.goalTypes?.find((g) => g.value === goalType)?.defaultGoalText ?? '';
    if (text) {
      control.setValue(text, { emitEvent: false });
    }
    control.disable({ emitEvent: false });
  }

  levelValue(label: string): string {
    return label.trim().toLowerCase();
  }

  save(): void {
    if (this.form.invalid) {
      return;
    }
    const body = this.form.getRawValue();
    this.api
      .updateProfile(body)
      .then(() => this.account.update(body))
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Profile saved', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }

  saveSkill(row: SkillRow, level: string, years: number): void {
    const graphSkillId = row.graphSkillId;
    if (!graphSkillId) {
      return;
    }
    this.savingSkillId.set(graphSkillId);
    this.api
      .upsertProfileSkill({ graphSkillId, level, years })
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Skill updated', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }))
      .finally(() => this.savingSkillId.set(null));
  }

  removeSkill(row: SkillRow): void {
    const graphSkillId = row.graphSkillId;
    if (!graphSkillId) {
      return;
    }
    this.savingSkillId.set(graphSkillId);
    this.api
      .deleteProfileSkill(graphSkillId)
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Skill removed', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }))
      .finally(() => this.savingSkillId.set(null));
  }

  addSkill(id: number): void {
    this.addSkillSearch.setValue('');
    this.savingSkillId.set(id);
    this.api
      .upsertProfileSkill({ graphSkillId: id, level: 'learning', years: 0 })
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Skill added', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }))
      .finally(() => this.savingSkillId.set(null));
  }
}