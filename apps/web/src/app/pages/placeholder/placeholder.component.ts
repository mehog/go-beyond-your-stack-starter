import { Component, input } from '@angular/core';

@Component({
  selector: 'app-placeholder',
  standalone: true,
  template: `<section class="panel"><h1>{{ title() }}</h1><p class="muted">Coming soon in Angular UI.</p></section>`,
  styles: [
    `
      .muted {
        color: #64748b;
      }
    `,
  ],
})
export class PlaceholderComponent {
  readonly title = input.required<string>();
}