import { Component, input } from '@angular/core';
import { MatCardModule } from '@angular/material/card';

@Component({
  selector: 'app-plan-error',
  standalone: true,
  imports: [MatCardModule],
  template: `
    @if (message()) {
      <mat-card class="plan-error" appearance="outlined">
        <mat-card-content>{{ message() }}</mat-card-content>
      </mat-card>
    }
  `,
})
export class PlanErrorComponent {
  readonly message = input('');
}