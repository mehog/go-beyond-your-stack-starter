import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { FormControl, ReactiveFormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { MatAutocompleteModule } from '@angular/material/autocomplete';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatSelectModule } from '@angular/material/select';
import { MatSnackBar } from '@angular/material/snack-bar';
import { ApiClient } from '../../core/api-client.service';
import { DashboardService } from '../../core/dashboard.service';
import { MetaService } from '../../core/meta.service';
import { PathStep } from '../../models/api';
import { PlanErrorComponent } from '../../shared/plan-error.component';

const LEVEL_RANK: Record<string, number> = {
  none: 0,
  learning: 1,
  working: 2,
  strong: 3,
};

const TARGET_OPTIONS = [
  { value: 'learning', label: 'Learning' },
  { value: 'working', label: 'Working' },
  { value: 'strong', label: 'Strong' },
];

@Component({
  selector: 'app-gap',
  standalone: true,
  imports: [
    ReactiveFormsModule,
    RouterLink,
    MatAutocompleteModule,
    MatButtonModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    MatSelectModule,
    MatProgressSpinnerModule,
    PlanErrorComponent,
  ],
  templateUrl: './gap.component.html',
  styleUrl: './gap.component.scss',
})
export class GapComponent implements OnInit {
  private readonly api = inject(ApiClient);
  private readonly snackBar = inject(MatSnackBar);

  readonly targetOptions = TARGET_OPTIONS;
  readonly showRequirementForm = signal(false);

  private readonly addedSnack = 'Added to your goal';

  readonly skillSearch = new FormControl('', { nonNullable: true });
  readonly customSkillName = new FormControl('', { nonNullable: true });
  readonly targetLevel = new FormControl('learning', { nonNullable: true });
  readonly skillSearchText = signal('');

  readonly gapKeys = computed(() => {
    const d = this.dashboard.data();
    const keys = new Set<string>();
    if (!d) {
      return keys;
    }
    for (const step of [...d.gap, ...(d.atTarget ?? []), ...(d.waivedSkills ?? [])]) {
      keys.add(step.skillKey);
    }
    return keys;
  });

  readonly addablePicks = computed(() => {
    if (this.dashboard.data()?.profile.useAiGraph) {
      return [];
    }
    const inGoal = this.gapKeys();
    return (this.meta.meta()?.graphPicks ?? []).filter((p) => !this.hasGraphInGoal(inGoal, p.id));
  });

  readonly filteredGraphSkills = computed(() => {
    if (this.dashboard.data()?.profile.useAiGraph) {
      return [];
    }
    const inGoal = this.gapKeys();
    const q = this.skillSearchText().trim().toLowerCase();
    const skills = this.meta.meta()?.graphSkills ?? [];
    const out: { id: number; name: string }[] = [];
    for (const sk of skills) {
      if (this.hasGraphInGoal(inGoal, sk.id)) {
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
    void this.dashboard.refresh();
    this.skillSearch.valueChanges.subscribe((v) => this.skillSearchText.set(v));
  }

  private hasGraphInGoal(keys: Set<string>, graphId: number): boolean {
    return keys.has(`g:${graphId}`);
  }

  levelGapLabel(step: PathStep): string {
    const curRank = LEVEL_RANK[step.currentLevel.toLowerCase()] ?? 0;
    const tgtRank = LEVEL_RANK[step.targetLevel.toLowerCase()] ?? 0;
    const delta = Math.max(0, tgtRank - curRank);
    let text = `${step.currentLevel} → ${step.targetLevel}`;
    if (delta > 0) {
      text += ` (+${delta})`;
    }
    return text;
  }

  requiredByHint(step: PathStep): string | null {
    if (step.canSkip !== false || !step.skipBlockedReason?.trim()) {
      return null;
    }
    return step.skipBlockedReason.trim();
  }

  toggleRequirementForm(): void {
    this.showRequirementForm.update((v) => !v);
  }

  skip(step: PathStep): void {
    if (step.canSkip === false) {
      return;
    }
    this.api
      .waiveGap({ skillKey: step.skillKey, graphSkillId: step.graphSkillId })
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Skipped for your plan', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }

  restore(step: PathStep): void {
    this.api
      .restoreGap(step.skillKey)
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Skill restored', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }

  addPick(id: number): void {
    this.api
      .addGapRequirement({ graphSkillId: id, targetLevel: this.targetLevel.value })
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open(this.addedSnack, 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }

  addGraphSkill(id: number): void {
    this.skillSearch.setValue('');
    this.addPick(id);
  }

  addCustom(): void {
    const name = this.customSkillName.value.trim();
    if (!name) {
      return;
    }
    this.api
      .addGapRequirement({
        customSkillName: name,
        targetLevel: this.targetLevel.value,
      })
      .then(() => {
        this.customSkillName.setValue('');
        this.showRequirementForm.set(false);
        return this.dashboard.refresh();
      })
      .then(() => this.snackBar.open(this.addedSnack, 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }
}