import { Routes } from '@angular/router';
import { accountGuard, guestGuard } from './core/auth.guards';
import { ShellComponent } from './layout/shell.component';
import { OverviewComponent } from './pages/overview/overview.component';
import { ProfileComponent } from './pages/profile/profile.component';
import { GapComponent } from './pages/gap/gap.component';
import { PathComponent } from './pages/path/path.component';
import { LearnComponent } from './pages/learn/learn.component';
import { ProgressComponent } from './pages/progress/progress.component';
import { AdvisorComponent } from './pages/advisor/advisor.component';
import { WelcomeComponent } from './pages/welcome/welcome.component';
import { LoginComponent } from './pages/login/login.component';

export const routes: Routes = [
  {
    path: 'welcome',
    component: WelcomeComponent,
    canActivate: [guestGuard],
    title: 'Welcome',
  },
  {
    path: 'login',
    component: LoginComponent,
    canActivate: [guestGuard],
    title: 'Log in',
  },
  {
    path: '',
    component: ShellComponent,
    canActivate: [accountGuard],
    children: [
      { path: '', component: OverviewComponent, title: 'Overview' },
      { path: 'profile', component: ProfileComponent, title: 'Skill profile' },
      { path: 'gap', component: GapComponent, title: 'Gap analysis' },
      { path: 'path', component: PathComponent, title: 'Learning path' },
      { path: 'path/:skillKey/learn', component: LearnComponent, title: 'Learn' },
      { path: 'progress', component: ProgressComponent, title: 'Progress' },
      { path: 'advisor', component: AdvisorComponent, title: 'Advisor' },
    ],
  },
];