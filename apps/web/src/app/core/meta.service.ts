import { Injectable, signal } from '@angular/core';
import { ApiClient } from './api-client.service';
import { Meta } from '../models/api';

@Injectable({ providedIn: 'root' })
export class MetaService {
  /** Set after GET /api/v1/meta; `ApiClient.meta()` already unwraps `{ data }`. */
  readonly meta = signal<Meta | null>(null);
  readonly loadError = signal('');

  constructor(private readonly api: ApiClient) {}

  init(): Promise<void> {
    return this.api
      .meta()
      .then((m) => {
        this.meta.set(m);
        this.loadError.set('');
      })
      .catch((e: Error) => {
        this.loadError.set(e.message);
        this.meta.set(null);
      });
  }
}