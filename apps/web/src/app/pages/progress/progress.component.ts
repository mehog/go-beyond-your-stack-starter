import { Component, OnInit } from '@angular/core';
import { RouterLink } from '@angular/router';
import { MatButtonModule } from '@angular/material/button';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatProgressBarModule } from '@angular/material/progress-bar';
import { Dashboard, PathStep } from '../../models/api';
import { DashboardService } from '../../core/dashboard.service';
import { PlanErrorComponent } from '../../shared/plan-error.component';

@Component({
  selector: 'app-progress',
  standalone: true,
  imports: [
    RouterLink,
    MatButtonModule,
    MatProgressSpinnerModule,
    MatProgressBarModule,
    PlanErrorComponent,
  ],
  templateUrl: './progress.component.html',
  styles: `
    .diff-block p {
      margin: 0.35rem 0;
    }
    .history-line {
      align-items: flex-start;
    }
  `,
})
export class ProgressComponent implements OnInit {
  constructor(readonly dashboard: DashboardService) {}

  ngOnInit(): void {
    void this.dashboard.refresh();
  }

  completedCount(d: Dashboard): number {
    return d.path.filter((s) => s.completed).length;
  }

  completedSteps(d: Dashboard): PathStep[] {
    return d.path.filter((s) => s.completed);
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

  join(items: string[]): string {
    return items?.length ? items.join(', ') : '—';
  }
}