import { Injectable, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { firstValueFrom } from 'rxjs';
import { environment } from '../../environments/environment';
import { ApiEnvelope } from '../models/api';

@Injectable({ providedIn: 'root' })
export class SessionService {
  readonly csrfToken = signal('');

  constructor(private readonly http: HttpClient) {}

  init(): Promise<void> {
    return firstValueFrom(
      this.http.get<ApiEnvelope<{ csrfToken: string }>>(`${environment.apiBase}/session`, {
        withCredentials: true,
      }),
    ).then((res) => {
      const token = res.data?.csrfToken ?? '';
      this.csrfToken.set(token);
    });
  }
}