import { Injectable } from '@angular/core';
import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { firstValueFrom } from 'rxjs';
import { environment } from '../../environments/environment';
import {
  ApiEnvelope,
  Dashboard,
  Meta,
  ProfileSkillUpdate,
  ProfileUpdate,
} from '../models/api';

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

  addGapRequirement(opts: { graphSkillId?: number; customSkillName?: string }): Promise<void> {
    return this.data(
      firstValueFrom(
        this.http.post<ApiEnvelope<{ status: string }>>(
          `${environment.apiBase}/gap/requirements`,
          opts,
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

  async authRegister(email: string): Promise<{ email: string }> {
    return this.authRequest(`${environment.apiBase}/auth/register`, email);
  }

  async authLogin(email: string): Promise<{ email: string }> {
    return this.authRequest(`${environment.apiBase}/auth/login`, email);
  }

  async authDemo(): Promise<{ email: string }> {
    return this.data(
      firstValueFrom(
        this.http.post<ApiEnvelope<{ email: string }>>(
          `${environment.apiBase}/auth/demo`,
          {},
          { withCredentials: true },
        ),
      ),
    );
  }

  upsertProfileSkill(body: ProfileSkillUpdate): Promise<void> {
    return this.data(
      firstValueFrom(
        this.http.put<ApiEnvelope<{ status: string }>>(
          `${environment.apiBase}/profile/skills`,
          body,
          { withCredentials: true },
        ),
      ),
    ).then(() => undefined);
  }

  deleteProfileSkill(graphSkillId: number): Promise<void> {
    return this.data(
      firstValueFrom(
        this.http.delete<ApiEnvelope<{ status: string }>>(
          `${environment.apiBase}/profile/skills`,
          { withCredentials: true, body: { graphSkillId } },
        ),
      ),
    ).then(() => undefined);
  }

  private async authRequest(url: string, email: string): Promise<{ email: string }> {
    try {
      return await firstValueFrom(
        this.http.post<ApiEnvelope<{ email: string }>>(url, { email }, { withCredentials: true }),
      ).then((res) => this.data(Promise.resolve(res)));
    } catch (e) {
      if (e instanceof HttpErrorResponse) {
        const msg =
          (e.error as ApiEnvelope<unknown>)?.error?.message ??
          (typeof e.error === 'object' && e.error && 'message' in e.error
            ? String((e.error as { message: string }).message)
            : e.message);
        const err = new Error(msg) as Error & { httpStatus?: number };
        err.httpStatus = e.status;
        throw err;
      }
      throw e;
    }
  }
}