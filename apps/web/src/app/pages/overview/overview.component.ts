import { Component, OnInit } from '@angular/core';
import { RouterLink } from '@angular/router';
import { MatCardModule } from '@angular/material/card';
import { MatButtonModule } from '@angular/material/button';
import { MatChipsModule } from '@angular/material/chips';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatProgressBarModule } from '@angular/material/progress-bar';
import { DashboardService } from '../../core/dashboard.service';
import { PlanErrorComponent } from '../../shared/plan-error.component';

@Component({
  selector: 'app-overview',
  standalone: true,
  imports: [
    RouterLink,
    MatCardModule,
    MatButtonModule,
    MatChipsModule,
    MatProgressSpinnerModule,
    MatProgressBarModule,
    PlanErrorComponent,
  ],
  templateUrl: './overview.component.html',
})
export class OverviewComponent implements OnInit {
  constructor(readonly dashboard: DashboardService) {}

  ngOnInit(): void {
    if (!this.dashboard.data()) {
      void this.dashboard.refresh();
    }
  }
}