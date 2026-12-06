import { Component, OnDestroy, OnInit, computed, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { MatButtonModule } from '@angular/material/button';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatSnackBar } from '@angular/material/snack-bar';
import { ApiClient } from '../../core/api-client.service';
import { buildProposalView } from '../../core/advisor-proposal';
import { showDemoFeatures } from '../../core/demo-profile';
import { DashboardService } from '../../core/dashboard.service';
import { MetaService } from '../../core/meta.service';
import { Dashboard, PendingProposal } from '../../models/api';
import { PlanErrorComponent } from '../../shared/plan-error.component';

@Component({
  selector: 'app-advisor',
  standalone: true,
  imports: [RouterLink, MatButtonModule, MatProgressSpinnerModule, PlanErrorComponent],
  templateUrl: './advisor.component.html',
  styleUrl: './advisor.component.scss',
})
export class AdvisorComponent implements OnInit, OnDestroy {
  private readonly api = inject(ApiClient);
  private readonly snackBar = inject(MatSnackBar);

  readonly requesting = signal(false);
  readonly advisoryUnavailable = signal(false);
  readonly failureMessage = signal<string | null>(null);
  readonly advisorInfo = signal<PendingProposal | null>(null);

  readonly proposalView = computed(() => {
    const d = this.dashboard.data();
    if (!d) {
      return null;
    }
    return buildProposalView(d);
  });

  constructor(
    readonly dashboard: DashboardService,
    readonly meta: MetaService,
  ) {}

  ngOnInit(): void {
    void this.dashboard.refresh().then((d) => this.clearLegacyEmptyPending(d));
  }

  ngOnDestroy(): void {
    this.advisorInfo.set(null);
  }

  experienceSummary(d: Dashboard): string {
    const names = (d.profileSkills ?? []).slice(0, 3).map((s) => s.name);
    return names.length ? names.join(', ') : 'No skills entered';
  }

  showDemoControls(): boolean {
    const d = this.dashboard.data();
    return showDemoFeatures(this.meta.meta(), d?.profile);
  }

  request(): void {
    this.beginRequest();
    this.api
      .requestAdvisor(false)
      .then((res) => {
        this.advisorInfo.set(res.info ?? null);
        return this.dashboard.refresh();
      })
      .then(() => this.snackBar.open('Advisor proposal ready', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 6000 }))
      .finally(() => this.requesting.set(false));
  }

  simulateFailure(): void {
    this.beginRequest();
    this.api
      .requestAdvisor(true)
      .then(() => this.dashboard.refresh())
      .catch((e: Error) => {
        this.advisoryUnavailable.set(true);
        this.failureMessage.set(e.message);
      })
      .finally(() => this.requesting.set(false));
  }

  private beginRequest(): void {
    this.requesting.set(true);
    this.advisoryUnavailable.set(false);
    this.failureMessage.set(null);
  }

  dismissInfo(): void {
    this.advisorInfo.set(null);
  }

  private clearLegacyEmptyPending(d: Dashboard | null): void {
    if (!d?.proposalId || !d.pendingProposal) {
      return;
    }
    if ((d.pendingProposal.proposals?.length ?? 0) > 0) {
      return;
    }
    void this.api.rejectAdvisor(d.proposalId).then(() => this.dashboard.refresh());
  }

  accept(proposalId: number): void {
    this.api
      .acceptAdvisor(proposalId)
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Proposal accepted', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }

  reject(proposalId: number): void {
    this.api
      .rejectAdvisor(proposalId)
      .then(() => this.dashboard.refresh())
      .then(() => this.snackBar.open('Proposal dismissed', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }
}