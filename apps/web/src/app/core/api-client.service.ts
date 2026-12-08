import { Injectable } from '@angular/core';
import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { firstValueFrom, Observable } from 'rxjs';
import { environment } from '../../environments/environment';
import {
  AdvisorRequestResult,
  ApiEnvelope,
  Dashboard,
  Meta,
  GraphCommitBody,
  GoalValidation,
  LearnData,
  KnowledgeCheck,
  KnowledgeCheckSummary,
  GraphDraft,
  GraphSuggestInput,
  ProfileSkillUpdate,
  ProfileUpdate,
} from '../models/api';

@Injectable({ providedIn: 'root' })
export class ApiClient {
  constructor(private readonly http: HttpClient) {}

  private unwrapEnvelope<T>(res: ApiEnvelope<T>): T {
    if (res.error?.message) {
      throw new Error(res.error.message);
    }
    if (res.data === undefined) {
      throw new Error('empty response');
    }
    return res.data;
  }

  private clientError(e: HttpErrorResponse): Error & { httpStatus?: number } {
    const msg =
      (e.error as ApiEnvelope<unknown>)?.error?.message ??
      (typeof e.error === 'object' && e.error && 'message' in e.error
        ? String((e.error as { message: string }).message)
        : e.message);
    const err = new Error(msg) as Error & { httpStatus?: number };
    err.httpStatus = e.status;
    return err;
  }

  private async fromHttp<T>(obs: Observable<ApiEnvelope<T>>): Promise<T> {
    try {
      const res = await firstValueFrom(obs);
      return this.unwrapEnvelope(res);
    } catch (e) {
      if (e instanceof HttpErrorResponse) {
        throw this.clientError(e);
      }
      throw e;
    }
  }

  dashboard(): Promise<Dashboard> {
    return this.fromHttp(
      this.http.get<ApiEnvelope<Dashboard>>(`${environment.apiBase}/dashboard`, {
        withCredentials: true,
      }),
    );
  }

  meta(): Promise<Meta> {
    return this.fromHttp(
      this.http.get<ApiEnvelope<Meta>>(`${environment.apiBase}/meta`, { withCredentials: true }),
    );
  }

  updateProfile(body: ProfileUpdate, profileId?: number): Promise<void> {
    const headers = profileId ? { 'X-Profile-Id': String(profileId) } : undefined;
    return this.fromHttp(
      this.http.put<ApiEnvelope<{ status: string }>>(`${environment.apiBase}/profile`, body, {
        withCredentials: true,
        headers,
      }),
    ).then(() => undefined);
  }

  validateGoal(body: GraphSuggestInput): Promise<GoalValidation> {
    return this.fromHttp(
      this.http.post<ApiEnvelope<GoalValidation>>(`${environment.apiBase}/goal/validate`, body, {
        withCredentials: true,
      }),
    );
  }

  suggestGraph(body: GraphSuggestInput): Promise<GraphDraft> {
    return this.fromHttp(
      this.http.post<ApiEnvelope<GraphDraft>>(`${environment.apiBase}/graph/suggest`, body, {
        withCredentials: true,
      }),
    );
  }

  commitGraph(body: GraphCommitBody, profileId: number): Promise<void> {
    return this.fromHttp(
      this.http.post<ApiEnvelope<{ status: string }>>(
        `${environment.apiBase}/graph/commit`,
        body,
        {
          withCredentials: true,
          headers: { 'X-Profile-Id': String(profileId) },
        },
      ),
    ).then(() => undefined);
  }

  waiveGap(opts: { skillKey?: string; graphSkillId?: number }): Promise<void> {
    return this.fromHttp(
      this.http.post<ApiEnvelope<{ status: string }>>(
        `${environment.apiBase}/gap/waivers`,
        opts,
        { withCredentials: true },
      ),
    ).then(() => undefined);
  }

  restoreGap(skillKey: string): Promise<void> {
    return this.fromHttp(
      this.http.delete<ApiEnvelope<{ status: string }>>(
        `${environment.apiBase}/gap/waivers`,
        { withCredentials: true, body: { skillKey } },
      ),
    ).then(() => undefined);
  }

  addGapRequirement(opts: {
    graphSkillId?: number;
    customSkillName?: string;
    targetLevel?: string;
  }): Promise<void> {
    return this.fromHttp(
      this.http.post<ApiEnvelope<{ status: string }>>(
        `${environment.apiBase}/gap/requirements`,
        opts,
        { withCredentials: true },
      ),
    ).then(() => undefined);
  }

  getLearn(skillKey: string): Promise<LearnData> {
    return this.fromHttp(
      this.http.get<ApiEnvelope<LearnData>>(
        `${environment.apiBase}/learn/${encodeURIComponent(skillKey)}`,
        { withCredentials: true },
      ),
    );
  }

  generateLessons(skillKey: string, replace = false): Promise<LearnData> {
    const q = replace ? '?replace=1' : '';
    return this.fromHttp(
      this.http.post<ApiEnvelope<LearnData>>(
        `${environment.apiBase}/learn/${encodeURIComponent(skillKey)}/lessons/generate${q}`,
        {},
        { withCredentials: true },
      ),
    );
  }

  listChecks(lessonId: number): Promise<KnowledgeCheckSummary[]> {
    return this.fromHttp(
      this.http.get<ApiEnvelope<KnowledgeCheckSummary[]>>(
        `${environment.apiBase}/lessons/${lessonId}/checks`,
        { withCredentials: true },
      ),
    );
  }

  createCheck(lessonId: number, kind: 'quiz' | 'flashcards'): Promise<KnowledgeCheck> {
    return this.fromHttp(
      this.http.post<ApiEnvelope<KnowledgeCheck>>(
        `${environment.apiBase}/lessons/${lessonId}/checks`,
        { kind },
        { withCredentials: true },
      ),
    );
  }

  getCheck(checkId: number): Promise<KnowledgeCheck> {
    return this.fromHttp(
      this.http.get<ApiEnvelope<KnowledgeCheck>>(`${environment.apiBase}/checks/${checkId}`, {
        withCredentials: true,
      }),
    );
  }

  recordCheckAttempt(checkId: number, score: number, total: number): Promise<KnowledgeCheckSummary> {
    return this.fromHttp(
      this.http.post<ApiEnvelope<KnowledgeCheckSummary>>(
        `${environment.apiBase}/checks/${checkId}/attempts`,
        { score, total },
        { withCredentials: true },
      ),
    );
  }

  completeStep(skillKey: string): Promise<void> {
    return this.fromHttp(
      this.http.post<ApiEnvelope<{ status: string }>>(
        `${environment.apiBase}/path/complete`,
        { skillKey },
        { withCredentials: true },
      ),
    ).then(() => undefined);
  }

  requestAdvisor(simulateFailure = false): Promise<AdvisorRequestResult> {
    return this.fromHttp(
      this.http.post<ApiEnvelope<AdvisorRequestResult>>(
        `${environment.apiBase}/advisor/request`,
        { simulateFailure },
        { withCredentials: true },
      ),
    );
  }

  acceptAdvisor(proposalId: number): Promise<void> {
    return this.fromHttp(
      this.http.post<ApiEnvelope<{ status: string }>>(
        `${environment.apiBase}/advisor/accept`,
        { proposalId },
        { withCredentials: true },
      ),
    ).then(() => undefined);
  }

  rejectAdvisor(proposalId: number): Promise<void> {
    return this.fromHttp(
      this.http.post<ApiEnvelope<{ status: string }>>(
        `${environment.apiBase}/advisor/reject`,
        { proposalId },
        { withCredentials: true },
      ),
    ).then(() => undefined);
  }

  demoReset(): Promise<{ profileId: number }> {
    return this.fromHttp(
      this.http.post<ApiEnvelope<{ status: string; profileId: number }>>(
        `${environment.apiBase}/demo/reset`,
        {},
        { withCredentials: true },
      ),
    );
  }

  async authRegister(email: string): Promise<{ email: string; profileId: number }> {
    return this.authRequest(`${environment.apiBase}/auth/register`, email);
  }

  async authLogin(email: string): Promise<{ email: string; profileId: number }> {
    return this.authRequest(`${environment.apiBase}/auth/login`, email);
  }

  async authDemo(): Promise<{ email: string; profileId: number }> {
    return this.fromHttp(
      this.http.post<ApiEnvelope<{ email: string; profileId: number }>>(
        `${environment.apiBase}/auth/demo`,
        {},
        { withCredentials: true },
      ),
    );
  }

  upsertProfileSkill(body: ProfileSkillUpdate): Promise<void> {
    return this.fromHttp(
      this.http.put<ApiEnvelope<{ status: string }>>(
        `${environment.apiBase}/profile/skills`,
        body,
        { withCredentials: true },
      ),
    ).then(() => undefined);
  }

  deleteProfileSkill(opts: { graphSkillId?: number; skillKey?: string }): Promise<void> {
    return this.fromHttp(
      this.http.delete<ApiEnvelope<{ status: string }>>(
        `${environment.apiBase}/profile/skills`,
        { withCredentials: true, body: opts },
      ),
    ).then(() => undefined);
  }

  private async authRequest(
    url: string,
    email: string,
  ): Promise<{ email: string; profileId: number }> {
    try {
      const res = await firstValueFrom(
        this.http.post<ApiEnvelope<{ email: string; profileId: number }>>(
          url,
          { email },
          { withCredentials: true },
        ),
      );
      return this.unwrapEnvelope(res);
    } catch (e) {
      if (e instanceof HttpErrorResponse) {
        throw this.clientError(e);
      }
      throw e;
    }
  }
}