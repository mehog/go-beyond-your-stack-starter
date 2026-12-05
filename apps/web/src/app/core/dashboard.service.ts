import { Injectable, signal } from '@angular/core';
import { ApiClient } from './api-client.service';
import { Dashboard } from '../models/api';

@Injectable({ providedIn: 'root' })
export class DashboardService {
  readonly data = signal<Dashboard | null>(null);
  readonly loading = signal(false);
  readonly error = signal('');

  constructor(private readonly api: ApiClient) {}

  refresh(): Promise<Dashboard | null> {
    this.loading.set(true);
    this.error.set('');
    return this.api
      .dashboard()
      .then((d) => {
        this.data.set(d);
        return d;
      })
      .catch((e: Error) => {
        this.error.set(e.message);
        return null;
      })
      .finally(() => this.loading.set(false));
  }
}