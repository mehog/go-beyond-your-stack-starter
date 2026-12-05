import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { firstValueFrom } from 'rxjs';
import { environment } from '../../environments/environment';
import { ApiEnvelope, Dashboard, Meta, ProfileUpdate } from '../models/api';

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

  updateProfile(body: ProfileUpdate): Promise<void> {
    return this.data(
      firstValueFrom(
        this.http.put<ApiEnvelope<{ status: string }>>(`${environment.apiBase}/profile`, body, {
          withCredentials: true,
        }),
      ),
    ).then(() => undefined);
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

  completeStep(skillKey: string): Promise<void> {
    return this.data(
      firstValueFrom(
        this.http.post<ApiEnvelope<{ status: string }>>(
          `${environment.apiBase}/path/complete`,
          { skillKey },
          { withCredentials: true },
        ),
      ),
    ).then(() => undefined);
  }

  requestAdvisor(): Promise<void> {
    return this.data(
      firstValueFrom(
        this.http.post<ApiEnvelope<{ status: string }>>(
          `${environment.apiBase}/advisor/request`,
          {},
          { withCredentials: true },
        ),
      ),
    ).then(() => undefined);
  }

  acceptAdvisor(proposalId: number): Promise<void> {
    return this.data(
      firstValueFrom(
        this.http.post<ApiEnvelope<{ status: string }>>(
          `${environment.apiBase}/advisor/accept`,
          { proposalId },
          { withCredentials: true },
        ),
      ),
    ).then(() => undefined);
  }

  rejectAdvisor(proposalId: number): Promise<void> {
    return this.data(
      firstValueFrom(
        this.http.post<ApiEnvelope<{ status: string }>>(
          `${environment.apiBase}/advisor/reject`,
          { proposalId },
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