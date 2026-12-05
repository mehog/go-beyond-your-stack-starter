import { Component } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatDialogModule, MatDialogRef } from '@angular/material/dialog';

@Component({
  selector: 'app-reset-demo-dialog',
  standalone: true,
  imports: [MatDialogModule, MatButtonModule],
  template: `
    <h2 mat-dialog-title>Reset demo data?</h2>
    <mat-dialog-content>
      <p class="muted">This restores the example profile, path, and progress.</p>
    </mat-dialog-content>
    <mat-dialog-actions align="end">
      <button mat-button type="button" mat-dialog-close>Cancel</button>
      <button mat-flat-button color="primary" type="button" (click)="confirm()">Reset demo data</button>
    </mat-dialog-actions>
  `,
  styles: `
    .muted {
      color: var(--bs-muted);
      margin: 0;
    }
  `,
})
export class ResetDemoDialogComponent {
  constructor(private readonly ref: MatDialogRef<ResetDemoDialogComponent, boolean>) {}

  confirm(): void {
    this.ref.close(true);
  }
}