import { Routes } from '@angular/router';
import { ShellComponent } from './layout/shell.component';
import { GapComponent } from './pages/gap/gap.component';
import { PlaceholderComponent } from './pages/placeholder/placeholder.component';

export const routes: Routes = [
  {
    path: '',
    component: ShellComponent,
    children: [
      {
        path: '',
        component: PlaceholderComponent,
        data: { title: 'Overview' },
        title: 'Overview',
      },
      {
        path: 'profile',
        component: PlaceholderComponent,
        data: { title: 'Skill profile' },
      },
      { path: 'gap', component: GapComponent },
      {
        path: 'path',
        component: PlaceholderComponent,
        data: { title: 'Learning path' },
      },
      {
        path: 'progress',
        component: PlaceholderComponent,
        data: { title: 'Progress' },
      },
      {
        path: 'advisor',
        component: PlaceholderComponent,
        data: { title: 'Advisor' },
      },
    ],
  },
];