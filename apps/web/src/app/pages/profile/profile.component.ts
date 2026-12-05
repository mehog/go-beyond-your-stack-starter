import { DecimalPipe } from '@angular/common';
import { Component, OnInit, inject } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatCardModule } from '@angular/material/card';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import { MatButtonModule } from '@angular/material/button';
import { MatListModule } from '@angular/material/list';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatSnackBar } from '@angular/material/snack-bar';
import { AccountService } from '../../core/account.service';
import { ApiClient } from '../../core/api-client.service';
import { DashboardService } from '../../core/dashboard.service';
import { MetaService } from '../../core/meta.service';
import { PlanErrorComponent } from '../../shared/plan-error.component';

@Component({
  selector: 'app-profile',
  standalone: true,
  imports: [
    DecimalPipe,
    ReactiveFormsModule,
    MatCardModule,
    MatFormFieldModule,
    MatInputModule,
    MatSelectModule,
    MatButtonModule,
    MatListModule,
    MatProgressSpinnerModule,
    PlanErrorComponent,
  ],
  templateUrl: './profile.component.html',
})
export class ProfileComponent implements OnInit {
  private readonly fb = inject(FormBuilder);
  private readonly api = inject(ApiClient);
  private readonly snackBar = inject(MatSnackBar);
  private readonly account = inject(AccountService);

  readonly form = this.fb.nonNullable.group({
    displayName: ['', Validators.required],
    goalType: ['project', Validators.required],
    goalText: ['', Validators.required],
    dailyBudgetMinutes: [20, [Validators.required, Validators.min(5)]],
  });

  constructor(
    readonly dashboard: DashboardService,
    readonly meta: MetaService,
  ) {}

  ngOnInit(): void {
    void this.dashboard.refresh().then((d) => {
      if (d) {
        this.form.patchValue(d.profile);
      }
    });
  }

  save(): void {
    if (this.form.invalid) {
      return;
    }
    const body = this.form.getRawValue();
    this.api
      .updateProfile(body)
      .then(() => this.account.update(body))
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Profile saved', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }
}