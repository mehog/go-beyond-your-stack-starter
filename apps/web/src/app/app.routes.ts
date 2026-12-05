import { Routes } from '@angular/router';
import { ShellComponent } from './layout/shell.component';
import { OverviewComponent } from './pages/overview/overview.component';
import { ProfileComponent } from './pages/profile/profile.component';
import { GapComponent } from './pages/gap/gap.component';
import { PathComponent } from './pages/path/path.component';
import { ProgressComponent } from './pages/progress/progress.component';
import { AdvisorComponent } from './pages/advisor/advisor.component';

export const routes: Routes = [
  {
    path: '',
    component: ShellComponent,
    children: [
      { path: '', component: OverviewComponent, title: 'Overview' },
      { path: 'profile', component: ProfileComponent, title: 'Skill profile' },
      { path: 'gap', component: GapComponent, title: 'Gap analysis' },
      { path: 'path', component: PathComponent, title: 'Learning path' },
      { path: 'progress', component: ProgressComponent, title: 'Progress' },
      { path: 'advisor', component: AdvisorComponent, title: 'Advisor' },
    ],
  },
];