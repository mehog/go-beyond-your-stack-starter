import { Component, OnInit, inject, signal } from '@angular/core';
import { MatCardModule } from '@angular/material/card';
import { MatButtonModule } from '@angular/material/button';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatSnackBar } from '@angular/material/snack-bar';
import { ApiClient } from '../../core/api-client.service';
import { DashboardService } from '../../core/dashboard.service';
import { MetaService } from '../../core/meta.service';
import { PlanErrorComponent } from '../../shared/plan-error.component';

@Component({
  selector: 'app-advisor',
  standalone: true,
  imports: [
    MatCardModule,
    MatButtonModule,
    MatProgressSpinnerModule,
    PlanErrorComponent,
  ],
  templateUrl: './advisor.component.html',
  styleUrl: './advisor.component.scss',
})
export class AdvisorComponent implements OnInit {
  private readonly api = inject(ApiClient);
  private readonly snackBar = inject(MatSnackBar);

  readonly requesting = signal(false);

  constructor(
    readonly dashboard: DashboardService,
    readonly meta: MetaService,
  ) {}

  skillName(graphId?: number): string {
    if (!graphId) {
      return '';
    }
    const sk = this.meta.meta()?.graphSkills?.find((s) => s.id === graphId);
    return sk?.name ?? `skill ${graphId}`;
  }

  ngOnInit(): void {
    void this.dashboard.refresh();
  }

  request(): void {
    this.requesting.set(true);
    this.api
      .requestAdvisor()
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Advisor proposal ready', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 6000 }))
      .finally(() => this.requesting.set(false));
  }

  accept(proposalId: number): void {
    this.api
      .acceptAdvisor(proposalId)
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Proposal accepted', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }

  reject(proposalId: number): void {
    this.api
      .rejectAdvisor(proposalId)
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Proposal rejected', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }
}