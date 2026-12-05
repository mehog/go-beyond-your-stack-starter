import { Component, OnInit, computed, inject } from '@angular/core';
import { MatCardModule } from '@angular/material/card';
import { MatButtonModule } from '@angular/material/button';
import { MatChipsModule } from '@angular/material/chips';
import { MatListModule } from '@angular/material/list';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatSnackBar } from '@angular/material/snack-bar';
import { ApiClient } from '../../core/api-client.service';
import { DashboardService } from '../../core/dashboard.service';
import { MetaService } from '../../core/meta.service';
import { PathStep } from '../../models/api';
import { PlanErrorComponent } from '../../shared/plan-error.component';

@Component({
  selector: 'app-gap',
  standalone: true,
  imports: [
    MatCardModule,
    MatButtonModule,
    MatChipsModule,
    MatListModule,
    MatProgressSpinnerModule,
    PlanErrorComponent,
  ],
  templateUrl: './gap.component.html',
  styleUrl: './gap.component.scss',
})
export class GapComponent implements OnInit {
  private readonly api = inject(ApiClient);
  private readonly snackBar = inject(MatSnackBar);

  readonly graphPicks = computed(() => this.meta.meta()?.graphPicks ?? []);

  constructor(
    readonly dashboard: DashboardService,
    readonly meta: MetaService,
  ) {}

  ngOnInit(): void {
    void this.dashboard.refresh();
  }

  waive(step: PathStep): void {
    const id = step.graphSkillId;
    if (!id) {
      return;
    }
    this.api
      .waiveGap(id)
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Requirement waived', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }

  addPick(id: number): void {
    this.api
      .addGapRequirement(id)
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Skill added to gap', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }
}