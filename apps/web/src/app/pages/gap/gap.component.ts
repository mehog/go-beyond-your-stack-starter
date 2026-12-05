import { Component, OnInit, computed, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ApiClient } from '../../core/api-client.service';
import { MetaService } from '../../core/meta.service';
import { Dashboard, PathStep } from '../../models/api';

@Component({
  selector: 'app-gap',
  standalone: true,
  imports: [CommonModule],
  templateUrl: './gap.component.html',
  styleUrl: './gap.component.scss',
})
export class GapComponent implements OnInit {
  readonly loading = signal(true);
  readonly error = signal('');
  readonly planError = signal('');
  readonly gap = signal<PathStep[]>([]);

  readonly graphPicks = computed(() => this.metaService.meta()?.graphPicks ?? []);

  constructor(
    private readonly api: ApiClient,
    private readonly metaService: MetaService,
  ) {}

  ngOnInit(): void {
    this.reload();
  }

  reload(): void {
    this.loading.set(true);
    this.error.set('');
    this.api
      .dashboard()
      .then((d: Dashboard) => {
        this.gap.set(d.gap);
        this.planError.set(d.planError ?? '');
      })
      .catch((e: Error) => this.error.set(e.message))
      .finally(() => this.loading.set(false));
  }

  waive(step: PathStep): void {
    const id = step.graphSkillId;
    if (!id) {
      return;
    }
    this.error.set('');
    this.api
      .waiveGap(id)
      .then(() => this.reload())
      .catch((e: Error) => this.error.set(e.message));
  }

  addPick(id: number): void {
    this.error.set('');
    this.api
      .addGapRequirement(id)
      .then(() => this.reload())
      .catch((e: Error) => this.error.set(e.message));
  }
}