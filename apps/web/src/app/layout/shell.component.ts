import { Component, OnInit, inject, signal } from '@angular/core';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { BreakpointObserver, Breakpoints } from '@angular/cdk/layout';
import { MatSidenavModule } from '@angular/material/sidenav';
import { MatListModule } from '@angular/material/list';
import { MatToolbarModule } from '@angular/material/toolbar';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressBarModule } from '@angular/material/progress-bar';
import { MatSnackBar, MatSnackBarModule } from '@angular/material/snack-bar';
import { MetaService } from '../core/meta.service';
import { DashboardService } from '../core/dashboard.service';
import { AccountService } from '../core/account.service';
import { ApiClient } from '../core/api-client.service';

@Component({
  selector: 'app-shell',
  standalone: true,
  imports: [
    RouterOutlet,
    RouterLink,
    RouterLinkActive,
    MatSidenavModule,
    MatListModule,
    MatToolbarModule,
    MatButtonModule,
    MatIconModule,
    MatProgressBarModule,
    MatSnackBarModule,
  ],
  templateUrl: './shell.component.html',
  styleUrl: './shell.component.scss',
})
export class ShellComponent implements OnInit {
  private readonly breakpoint = inject(BreakpointObserver);
  private readonly snackBar = inject(MatSnackBar);
  private readonly router = inject(Router);

  readonly sidenavMode = signal<'side' | 'over'>('side');
  readonly sidenavOpened = signal(true);

  constructor(
    readonly metaService: MetaService,
    readonly dashboardService: DashboardService,
    readonly accountService: AccountService,
    private readonly api: ApiClient,
  ) {}

  ngOnInit(): void {
    void this.dashboardService.refresh();
    this.breakpoint.observe([Breakpoints.Handset, Breakpoints.TabletPortrait]).subscribe((r) => {
      const small = r.matches;
      this.sidenavMode.set(small ? 'over' : 'side');
      this.sidenavOpened.set(!small);
    });
  }

  navItems() {
    const m = this.metaService.meta();
    if (m?.nav?.length) {
      return m.nav;
    }
    return [
      { key: 'overview', label: 'Overview', route: '/' },
      { key: 'gap', label: 'Gap analysis', route: '/gap' },
    ];
  }

  toggleSidenav(): void {
    this.sidenavOpened.update((v) => !v);
  }

  closeSidenavOnMobile(): void {
    if (this.sidenavMode() === 'over') {
      this.sidenavOpened.set(false);
    }
  }

  resetDemo(): void {
    this.api
      .demoReset()
      .then(() => this.dashboardService.refresh())
      .then(() => this.snackBar.open('Demo data reset', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }

  logout(): void {
    this.accountService.clear();
    void this.router.navigate(['/login']);
  }
}