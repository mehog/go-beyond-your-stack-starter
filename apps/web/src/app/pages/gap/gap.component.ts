import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { FormControl, ReactiveFormsModule } from '@angular/forms';
import { MatAutocompleteModule } from '@angular/material/autocomplete';
import { MatCardModule } from '@angular/material/card';
import { MatButtonModule } from '@angular/material/button';
import { MatChipsModule } from '@angular/material/chips';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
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

@Component({
  selector: 'app-gap',
  standalone: true,
  imports: [
    ReactiveFormsModule,
    MatAutocompleteModule,
    MatCardModule,
    MatButtonModule,
    MatChipsModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    MatProgressSpinnerModule,
    PlanErrorComponent,
  ],
  templateUrl: './gap.component.html',
  styleUrl: './gap.component.scss',
})
export class GapComponent implements OnInit {
  private readonly api = inject(ApiClient);
  private readonly snackBar = inject(MatSnackBar);

  private readonly addedSnack = 'Added to your goal';

  readonly skillSearch = new FormControl('', { nonNullable: true });
  readonly customSkillName = new FormControl('', { nonNullable: true });
  readonly skillSearchText = signal('');

  readonly gapGraphIds = computed(() => {
    const d = this.dashboard.data();
    if (!d) {
      return new Set<number>();
    }
    const ids = new Set<number>();
    for (const step of d.gap) {
      if (step.graphSkillId) {
        ids.add(step.graphSkillId);
      }
    }
    return ids;
  });

  readonly addablePicks = computed(() => {
    const inGap = this.gapGraphIds();
    return (this.meta.meta()?.graphPicks ?? []).filter((p) => !inGap.has(p.id));
  });

  readonly filteredGraphSkills = computed(() => {
    const inGap = this.gapGraphIds();
    const q = this.skillSearchText().trim().toLowerCase();
    const skills = this.meta.meta()?.graphSkills ?? [];
    const out: { id: number; name: string }[] = [];
    for (const sk of skills) {
      if (inGap.has(sk.id)) {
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

  readonly showAddSkillCard = computed(() => {
    if (this.addablePicks().length > 0) {
      return true;
    }
    const skills = this.meta.meta()?.graphSkills ?? [];
    return skills.length > this.gapGraphIds().size;
  });

  constructor(
    readonly dashboard: DashboardService,
    readonly meta: MetaService,
  ) {}

  ngOnInit(): void {
    void this.dashboard.refresh();
    this.skillSearch.valueChanges.subscribe((v) => this.skillSearchText.set(v));
  }

  levelGapLabel(step: PathStep): string {
    const curRank = LEVEL_RANK[step.currentLevel.toLowerCase()] ?? 0;
    const tgtRank = LEVEL_RANK[step.targetLevel.toLowerCase()] ?? 0;
    const delta = Math.max(0, tgtRank - curRank);
    let text = `Current: ${step.currentLevel} → Target: ${step.targetLevel}`;
    if (delta > 0) {
      text += delta === 1 ? ' (+1 level)' : ` (+${delta} levels)`;
    }
    return text;
  }

  requiredByHint(step: PathStep): string | null {
    if (step.canSkip !== false || !step.skipBlockedReason?.trim()) {
      return null;
    }
    const raw = step.skipBlockedReason.trim();
    const skills = raw.replace(/^required by\s+/i, '');
    return `required by ${skills}`;
  }

  skip(step: PathStep): void {
    const id = step.graphSkillId;
    if (!id || step.canSkip === false) {
      return;
    }
    this.api
      .waiveGap(id)
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Skipped for your plan', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }

  addPick(id: number): void {
    this.api
      .addGapRequirement({ graphSkillId: id })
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
      .addGapRequirement({ customSkillName: name })
      .then(() => {
        this.customSkillName.setValue('');
        return this.dashboard.refresh();
      })
      .then(() => this.snackBar.open(this.addedSnack, 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }
}