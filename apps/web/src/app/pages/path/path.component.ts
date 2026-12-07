import { Component, OnInit, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import { MatButtonModule } from '@angular/material/button';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatProgressBarModule } from '@angular/material/progress-bar';
import { MatSnackBar } from '@angular/material/snack-bar';
import { ApiClient } from '../../core/api-client.service';
import { DashboardService } from '../../core/dashboard.service';
import { MetaService } from '../../core/meta.service';
import { Dashboard, PathStep } from '../../models/api';
import { PlanErrorComponent } from '../../shared/plan-error.component';

@Component({
  selector: 'app-path',
  standalone: true,
  imports: [
    RouterLink,
    MatButtonModule,
    MatProgressSpinnerModule,
    MatProgressBarModule,
    PlanErrorComponent,
  ],
  templateUrl: './path.component.html',
  styleUrl: './path.component.scss',
})
export class PathComponent implements OnInit {
  private readonly api = inject(ApiClient);
  private readonly snackBar = inject(MatSnackBar);
  private readonly meta = inject(MetaService);

  constructor(readonly dashboard: DashboardService) {}

  ngOnInit(): void {
    void this.meta.init();
    void this.dashboard.refresh();
  }

  /** "Start learning" is only offered for AI skill graph profiles with the flag on. */
  learningEnabled(d: Dashboard): boolean {
    return (this.meta.meta()?.aiPoweredGraph ?? false) && (d.profile.useAiGraph ?? false);
  }

  completedCount(d: Dashboard): number {
    return d.path.filter((s) => s.completed).length;
  }

  formatMinutes(min: number): string {
    const h = Math.floor(min / 60);
    const rest = min % 60;
    const parts: string[] = [];
    if (h) {
      parts.push(`${h} h`);
    }
    if (rest) {
      parts.push(`${rest} min`);
    }
    return parts.length ? parts.join(' ') : '0 min';
  }

  sessionsFor(minutes: number, budget: number): string {
    const n = Math.ceil(minutes / Math.max(budget, 1));
    return `${n} session${n === 1 ? '' : 's'}`;
  }

  complete(step: PathStep): void {
    this.api
      .completeStep(step.skillKey)
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Step marked complete', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }
}