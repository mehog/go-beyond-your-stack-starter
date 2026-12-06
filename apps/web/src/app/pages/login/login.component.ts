import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { AccountService } from '../../core/account.service';
import { ApiClient } from '../../core/api-client.service';
import { demoAccountLocalProfile } from '../../core/demo-goal';
import { MetaService } from '../../core/meta.service';

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [
    ReactiveFormsModule,
    RouterLink,
    MatButtonModule,
    MatCardModule,
    MatFormFieldModule,
    MatInputModule,
    MatProgressSpinnerModule,
  ],
  templateUrl: './login.component.html',
  styleUrl: './login.component.scss',
})
export class LoginComponent {
  private readonly fb = inject(FormBuilder);
  private readonly api = inject(ApiClient);
  private readonly account = inject(AccountService);
  private readonly router = inject(Router);
  private readonly meta = inject(MetaService);

  readonly submitting = signal(false);
  readonly error = signal('');

  readonly form = this.fb.nonNullable.group({
    email: ['', [Validators.required, Validators.email]],
  });

  submit(): void {
    if (this.form.invalid || this.submitting()) {
      return;
    }
    this.error.set('');
    this.submitting.set(true);
    const email = this.form.controls.email.value.trim();
    this.api
      .authLogin(email)
      .then((res) => {
        this.account.save({ email: res.email });
        return this.router.navigate(['/']);
      })
      .catch((e: Error & { httpStatus?: number }) => {
        if (e.httpStatus === 404) {
          this.error.set('No account found for this email. Register to get started.');
          return;
        }
        this.error.set(e.message || 'Log in failed');
      })
      .finally(() => this.submitting.set(false));
  }

  useDemoAccount(): void {
    if (this.submitting()) {
      return;
    }
    this.error.set('');
    this.submitting.set(true);
    void this.meta
      .init()
      .then(() => this.api.authDemo())
      .then((res) => {
        this.account.save(
          demoAccountLocalProfile(res.email, this.meta.meta()?.goalTypes),
        );
        return this.router.navigate(['/']);
      })
      .catch((e: Error) => this.error.set(e.message || 'Demo login failed'))
      .finally(() => this.submitting.set(false));
  }
}