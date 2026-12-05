import { Component, OnInit, inject } from '@angular/core';
import { MatCardModule } from '@angular/material/card';
import { MatListModule } from '@angular/material/list';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatSnackBar } from '@angular/material/snack-bar';
import { ApiClient } from '../../core/api-client.service';
import { DashboardService } from '../../core/dashboard.service';
import { PathStep } from '../../models/api';
import { PlanErrorComponent } from '../../shared/plan-error.component';

@Component({
  selector: 'app-path',
  standalone: true,
  imports: [
    MatCardModule,
    MatListModule,
    MatButtonModule,
    MatIconModule,
    MatProgressSpinnerModule,
    PlanErrorComponent,
  ],
  templateUrl: './path.component.html',
})
export class PathComponent implements OnInit {
  private readonly api = inject(ApiClient);
  private readonly snackBar = inject(MatSnackBar);

  constructor(readonly dashboard: DashboardService) {}

  ngOnInit(): void {
    void this.dashboard.refresh();
  }

  complete(step: PathStep): void {
    this.api
      .completeStep(step.skillKey)
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Step marked complete', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }
}