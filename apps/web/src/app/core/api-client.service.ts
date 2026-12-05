import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { firstValueFrom } from 'rxjs';
import { environment } from '../../environments/environment';
import { ApiEnvelope, Dashboard, Meta } from '../models/api';

@Injectable({ providedIn: 'root' })
export class ApiClient {
  constructor(private readonly http: HttpClient) {}

  private async data<T>(promise: Promise<ApiEnvelope<T>>): Promise<T> {
    const res = await promise;
    if (res.error?.message) {
      throw new Error(res.error.message);
    }
    if (res.data === undefined) {
      throw new Error('empty response');
    }
    return res.data;
  }

  dashboard(): Promise<Dashboard> {
    return this.data(
      firstValueFrom(
        this.http.get<ApiEnvelope<Dashboard>>(`${environment.apiBase}/dashboard`, {
          withCredentials: true,
        }),
      ),
    );
  }

  meta(): Promise<Meta> {
    return this.data(
      firstValueFrom(
        this.http.get<ApiEnvelope<Meta>>(`${environment.apiBase}/meta`, { withCredentials: true }),
      ),
    );
  }

  waiveGap(graphSkillId: number): Promise<void> {
    return this.data(
      firstValueFrom(
        this.http.post<ApiEnvelope<{ status: string }>>(
          `${environment.apiBase}/gap/waivers`,
          { graphSkillId },
          { withCredentials: true },
        ),
      ),
    ).then(() => undefined);
  }

  addGapRequirement(graphSkillId: number): Promise<void> {
    return this.data(
      firstValueFrom(
        this.http.post<ApiEnvelope<{ status: string }>>(
          `${environment.apiBase}/gap/requirements`,
          { graphSkillId },
          { withCredentials: true },
        ),
      ),
    ).then(() => undefined);
  }

  demoReset(): Promise<void> {
    return this.data(
      firstValueFrom(
        this.http.post<ApiEnvelope<{ status: string }>>(
          `${environment.apiBase}/demo/reset`,
          {},
          { withCredentials: true },
        ),
      ),
    ).then(() => undefined);
  }
}