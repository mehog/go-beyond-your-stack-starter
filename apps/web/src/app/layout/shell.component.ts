import { Component, computed } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { CommonModule } from '@angular/common';
import { MetaService } from '../core/meta.service';
import { ApiClient } from '../core/api-client.service';

@Component({
  selector: 'app-shell',
  standalone: true,
  imports: [CommonModule, RouterOutlet, RouterLink, RouterLinkActive],
  templateUrl: './shell.component.html',
  styleUrl: './shell.component.scss',
})
export class ShellComponent {
  readonly nav = computed(() => {
    const m = this.metaService.meta();
    if (m?.nav?.length) {
      return m.nav.map((n) => ({ label: n.label, route: n.route }));
    }
    return [
      { label: 'Overview', route: '/' },
      { label: 'Gap analysis', route: '/gap' },
    ];
  });

  readonly demoResetEnabled = computed(() => this.metaService.meta()?.demoResetEnabled ?? false);
  readonly metaError = computed(() => this.metaService.loadError());

  constructor(
    private readonly metaService: MetaService,
    private readonly api: ApiClient,
  ) {}

  resetDemo(): void {
    this.api
      .demoReset()
      .then(() => window.location.reload())
      .catch((e: Error) => alert(e.message));
  }
}