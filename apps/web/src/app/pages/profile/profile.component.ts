import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { FormBuilder, FormControl, ReactiveFormsModule, Validators } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { MatAutocompleteModule } from '@angular/material/autocomplete';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatSnackBar } from '@angular/material/snack-bar';
import { AccountService } from '../../core/account.service';
import { ApiClient } from '../../core/api-client.service';
import {
  DEMO_CANONICAL_GOAL_TYPE,
  FIXED_TEMPLATE_HINT,
} from '../../core/demo-goal';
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
    RouterLink,
    MatAutocompleteModule,
    MatButtonModule,
    MatFormFieldModule,
    MatInputModule,
    MatSelectModule,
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
  readonly savingKey = signal<string | null>(null);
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

  readonly profileNames = computed(() => {
    const d = this.dashboard.data();
    const names = new Set<string>();
    if (!d) {
      return names;
    }
    for (const sk of d.profileSkills) {
      names.add(sk.name.toLowerCase());
    }
    return names;
  });

  readonly profileUsesAiGraph = computed(
    () => this.dashboard.data()?.profile.useAiGraph ?? false,
  );

  readonly addableSkills = computed(() => {
    if (this.profileUsesAiGraph()) {
      return [];
    }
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

  readonly fixedTemplateHint = FIXED_TEMPLATE_HINT;

  ngOnInit(): void {
    void this.meta.init().then(() => {
      this.syncGoalTypeLock();
      this.syncGoalTextField();
    });
    void this.dashboard.refresh().then((d) => {
      if (d) {
        this.form.patchValue(d.profile);
        this.enforceProjectGoalWhenFixedTemplate();
        this.syncGoalTypeLock();
        this.syncGoalTextField();
      }
    });
    this.form.controls.goalType.valueChanges.subscribe(() => {
      this.enforceProjectGoalWhenFixedTemplate();
      this.syncGoalTextField();
    });
    this.addSkillSearch.valueChanges.subscribe((v) => this.addSkillSearchText.set(v));
  }

  rowKey(sk: SkillRow): string {
    return sk.skillKey ?? sk.name;
  }

  aiGoalEnabled(): boolean {
    return this.meta.meta()?.aiGoalEnabled ?? false;
  }

  goalEditingUnlocked(): boolean {
    return this.aiGoalEnabled() || this.profileUsesAiGraph();
  }

  syncGoalTypeLock(): void {
    const control = this.form.controls.goalType;
    if (this.goalEditingUnlocked()) {
      control.enable({ emitEvent: false });
      return;
    }
    control.disable({ emitEvent: false });
  }

  enforceProjectGoalWhenFixedTemplate(): void {
    if (this.goalEditingUnlocked()) {
      return;
    }
    const goalTypeControl = this.form.controls.goalType;
    if (goalTypeControl.value !== DEMO_CANONICAL_GOAL_TYPE) {
      goalTypeControl.setValue(DEMO_CANONICAL_GOAL_TYPE, { emitEvent: false });
    }
    const text =
      this.meta.meta()?.goalTypes?.find((g) => g.value === DEMO_CANONICAL_GOAL_TYPE)
        ?.defaultGoalText ?? '';
    if (text) {
      this.form.controls.goalText.setValue(text, { emitEvent: false });
    }
  }

  syncGoalTextField(): void {
    const control = this.form.controls.goalText;
    if (this.goalEditingUnlocked()) {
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
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Profile saved', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }

  saveSkill(row: SkillRow, level: string, years: number): void {
    const key = this.rowKey(row);
    this.savingKey.set(key);
    const body = row.graphSkillId
      ? { graphSkillId: row.graphSkillId, level, years }
      : { customSkillName: row.name, level, years };
    this.api
      .upsertProfileSkill(body)
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Skill updated', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }))
      .finally(() => this.savingKey.set(null));
  }

  removeSkill(row: SkillRow): void {
    const key = this.rowKey(row);
    this.savingKey.set(key);
    const del = row.graphSkillId
      ? { graphSkillId: row.graphSkillId }
      : { skillKey: row.skillKey };
    this.api
      .deleteProfileSkill(del)
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Skill removed', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }))
      .finally(() => this.savingKey.set(null));
  }

  addSkillFromGraph(id: number): void {
    this.addSkillSearch.setValue('');
    this.savingKey.set(`g:${id}`);
    this.api
      .upsertProfileSkill({ graphSkillId: id, level: 'learning', years: 0 })
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Skill added', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }))
      .finally(() => this.savingKey.set(null));
  }

  addSkillByName(): void {
    const name = this.addSkillSearch.value.trim();
    if (!name) {
      return;
    }
    if (this.profileNames().has(name.toLowerCase())) {
      this.snackBar.open('Skill already on your profile', 'OK', { duration: 3000 });
      return;
    }
    this.savingKey.set(name);
    this.api
      .upsertProfileSkill({ customSkillName: name, level: 'learning', years: 0 })
      .then(() => {
        this.addSkillSearch.setValue('');
        return this.dashboard.refresh();
      })
      .then(() => this.snackBar.open('Skill added', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }))
      .finally(() => this.savingKey.set(null));
  }
}