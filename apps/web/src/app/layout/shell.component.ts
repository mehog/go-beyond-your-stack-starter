import { Component, OnInit, inject, signal } from '@angular/core';
import { ActivatedRoute, NavigationEnd, Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { BreakpointObserver, Breakpoints } from '@angular/cdk/layout';
import { filter, map } from 'rxjs';
import { toSignal } from '@angular/core/rxjs-interop';
import { MatSidenavModule } from '@angular/material/sidenav';
import { MatListModule } from '@angular/material/list';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatMenuModule } from '@angular/material/menu';
import { MatDialog, MatDialogModule } from '@angular/material/dialog';
import { MatSnackBar, MatSnackBarModule } from '@angular/material/snack-bar';
import { MetaService } from '../core/meta.service';
import { DashboardService } from '../core/dashboard.service';
import { AccountService } from '../core/account.service';
import { ApiClient } from '../core/api-client.service';
import { showDemoFeatures } from '../core/demo-profile';
import { ResetDemoDialogComponent } from './reset-demo-dialog.component';

@Component({
  selector: 'app-shell',
  standalone: true,
  imports: [
    RouterOutlet,
    RouterLink,
    RouterLinkActive,
    MatSidenavModule,
    MatListModule,
    MatButtonModule,
    MatIconModule,
    MatMenuModule,
    MatDialogModule,
    MatSnackBarModule,
  ],
  templateUrl: './shell.component.html',
  styleUrl: './shell.component.scss',
})
export class ShellComponent implements OnInit {
  private readonly breakpoint = inject(BreakpointObserver);
  private readonly snackBar = inject(MatSnackBar);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);
  private readonly dialog = inject(MatDialog);

  readonly sidenavMode = signal<'side' | 'over'>('side');
  readonly sidenavOpened = signal(true);

  private readonly pageTitleFromRoute = toSignal(
    this.router.events.pipe(
      filter((e): e is NavigationEnd => e instanceof NavigationEnd),
      map(() => ShellComponent.activeChildTitle(this.route)),
    ),
    { initialValue: 'Overview' },
  );

  /** Deepest activated child route title; safe while snapshots are not ready yet. */
  private static activeChildTitle(route: ActivatedRoute): string {
    let child = route.firstChild;
    while (child?.firstChild) {
      child = child.firstChild;
    }
    const title = child?.snapshot?.title;
    return typeof title === 'string' && title.length > 0 ? title : 'Overview';
  }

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

  pageTitle(): string {
    return this.pageTitleFromRoute() ?? 'Overview';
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

  /** Primary rail links; profile lives in the account menu instead. */
  sidenavNavItems() {
    return this.navItems().filter((item) => item.key !== 'profile');
  }

  profileNavItem() {
    return (
      this.navItems().find((item) => item.key === 'profile') ?? {
        key: 'profile',
        label: 'Skill profile',
        route: '/profile',
      }
    );
  }

  navIcon(key: string): string {
    const icons: Record<string, string> = {
      overview: 'dashboard',
      profile: 'person',
      gap: 'analytics',
      path: 'route',
      progress: 'schedule',
      advisor: 'auto_awesome',
    };
    return icons[key] ?? 'chevron_right';
  }

  displayName(): string {
    const d = this.dashboardService.data();
    if (d?.profile?.displayName) {
      return d.profile.displayName;
    }
    return 'Learner';
  }

  displayInitial(): string {
    const name = this.displayName().trim();
    return name ? name.charAt(0).toUpperCase() : '?';
  }

  showDemoReset(): boolean {
    const d = this.dashboardService.data();
    return showDemoFeatures(this.metaService.meta(), d?.profile);
  }

  toggleSidenav(): void {
    this.sidenavOpened.update((v) => !v);
  }

  closeSidenavOnMobile(): void {
    if (this.sidenavMode() === 'over') {
      this.sidenavOpened.set(false);
    }
  }

  confirmReset(): void {
    const ref = this.dialog.open(ResetDemoDialogComponent, { width: '400px' });
    ref.afterClosed().subscribe((confirmed) => {
      if (confirmed) {
        this.resetDemo();
      }
    });
  }

  resetDemo(): void {
    this.api
      .demoReset()
      .then((res) => {
        const current = this.accountService.account();
        if (current) {
          this.accountService.save({ ...current, profileId: res.profileId });
        }
        return this.dashboardService.refresh();
      })
      .then(() => this.snackBar.open('Demo data reset', 'OK', { duration: 3000 }))
      .catch((e: Error) => this.snackBar.open(e.message, 'Dismiss', { duration: 5000 }));
  }

  logout(): void {
    this.accountService.clear();
    void this.router.navigate(['/login']);
  }
}