import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideNoopAnimations } from '@angular/platform-browser/animations';
import { ActivatedRoute } from '@angular/router';
import { provideRouter } from '@angular/router';
import { provideHttpClient } from '@angular/common/http';
import { BreakpointObserver } from '@angular/cdk/layout';
import { Subject } from 'rxjs';
import { AccountService } from '../core/account.service';
import { DashboardService } from '../core/dashboard.service';
import { MetaService } from '../core/meta.service';
import { ShellComponent } from './shell.component';

type ShellRouteTitleFn = (route: ActivatedRoute) => string;
const shellRouteTitle = (ShellComponent as unknown as { activeChildTitle: ShellRouteTitleFn })
  .activeChildTitle;

describe('ShellComponent', () => {
  let breakpoint$: Subject<{ matches: boolean; breakpoints: Record<string, boolean> }>;

  beforeEach(async () => {
    breakpoint$ = new Subject();
    await TestBed.configureTestingModule({
      imports: [ShellComponent],
      providers: [
        provideNoopAnimations(),
        provideRouter([]),
        provideHttpClient(),
        {
          provide: BreakpointObserver,
          useValue: {
            observe: () => breakpoint$,
          },
        },
        {
          provide: DashboardService,
          useValue: {
            refresh: () => Promise.resolve(null),
            data: signal(null),
            loading: signal(false),
          },
        },
        { provide: MetaService, useValue: { meta: signal(null) } },
        { provide: AccountService, useValue: { account: signal(null), clear: () => undefined } },
      ],
    }).compileComponents();
  });

  it('initializes without throwing before NavigationEnd', () => {
    const fixture = TestBed.createComponent(ShellComponent);
    expect(fixture.componentInstance.pageTitle()).toBe('Overview');
  });

  it('resolves breadcrumb title only when child snapshot is ready', () => {
    const childWithoutSnapshot = { snapshot: undefined } as unknown as ActivatedRoute;
    const parent = { firstChild: childWithoutSnapshot } as unknown as ActivatedRoute;
    expect(shellRouteTitle(parent)).toBe('Overview');

    const childWithTitle = {
      snapshot: { title: 'Gap analysis' },
      firstChild: null,
    } as unknown as ActivatedRoute;
    const rooted = { firstChild: childWithTitle } as unknown as ActivatedRoute;
    expect(shellRouteTitle(rooted)).toBe('Gap analysis');
  });

  it('opens sidenav on desktop and closes on handset breakpoint', () => {
    const fixture = TestBed.createComponent(ShellComponent);
    fixture.componentInstance.ngOnInit();

    breakpoint$.next({ matches: false, breakpoints: {} });
    expect(fixture.componentInstance.sidenavMode()).toBe('side');
    expect(fixture.componentInstance.sidenavOpened()).toBe(true);

    breakpoint$.next({ matches: true, breakpoints: {} });
    expect(fixture.componentInstance.sidenavMode()).toBe('over');
    expect(fixture.componentInstance.sidenavOpened()).toBe(false);
  });

  it('closeSidenavOnMobile only affects over mode', () => {
    const fixture = TestBed.createComponent(ShellComponent);
    fixture.componentInstance.ngOnInit();

    breakpoint$.next({ matches: false, breakpoints: {} });
    fixture.componentInstance.sidenavOpened.set(true);
    fixture.componentInstance.closeSidenavOnMobile();
    expect(fixture.componentInstance.sidenavOpened()).toBe(true);

    breakpoint$.next({ matches: true, breakpoints: {} });
    fixture.componentInstance.sidenavOpened.set(true);
    fixture.componentInstance.closeSidenavOnMobile();
    expect(fixture.componentInstance.sidenavOpened()).toBe(false);
  });
});