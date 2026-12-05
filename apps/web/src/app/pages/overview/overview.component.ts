import { Component, OnInit } from '@angular/core';
import { RouterLink } from '@angular/router';
import { MatButtonModule } from '@angular/material/button';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatProgressBarModule } from '@angular/material/progress-bar';
import { Dashboard, PathStep } from '../../models/api';
import { DashboardService } from '../../core/dashboard.service';
import { PlanErrorComponent } from '../../shared/plan-error.component';

@Component({
  selector: 'app-overview',
  standalone: true,
  imports: [
    RouterLink,
    MatButtonModule,
    MatProgressSpinnerModule,
    MatProgressBarModule,
    PlanErrorComponent,
  ],
  templateUrl: './overview.component.html',
  styles: `
    .hero-cta {
      margin-top: 1rem;
    }
  `,
})
export class OverviewComponent implements OnInit {
  constructor(readonly dashboard: DashboardService) {}

  ngOnInit(): void {
    if (!this.dashboard.data()) {
      void this.dashboard.refresh();
    }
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

  /** Preview includes the real next step even when it is beyond the first three rows. */
  pathPreview(d: Dashboard): PathStep[] {
    const base = d.path.slice(0, 3);
    if (!d.nextStep) {
      return base;
    }
    if (base.some((s) => s.skillKey === d.nextStep!.skillKey)) {
      return base;
    }
    return [...base, d.nextStep];
  }
}