import { Component, OnInit } from '@angular/core';
import { MatCardModule } from '@angular/material/card';
import { MatListModule } from '@angular/material/list';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { DashboardService } from '../../core/dashboard.service';
import { PlanErrorComponent } from '../../shared/plan-error.component';

@Component({
  selector: 'app-progress',
  standalone: true,
  imports: [MatCardModule, MatListModule, MatProgressSpinnerModule, PlanErrorComponent],
  templateUrl: './progress.component.html',
})
export class ProgressComponent implements OnInit {
  constructor(readonly dashboard: DashboardService) {}

  ngOnInit(): void {
    void this.dashboard.refresh();
  }

  join(items: string[]): string {
    return items?.length ? items.join('; ') : '—';
  }
}