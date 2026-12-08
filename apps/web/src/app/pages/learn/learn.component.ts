import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { MatButtonModule } from '@angular/material/button';
import { MatExpansionModule } from '@angular/material/expansion';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatSnackBar } from '@angular/material/snack-bar';
import { MatDialog } from '@angular/material/dialog';
import { ApiClient } from '../../core/api-client.service';
import { LearnData, Lesson } from '../../models/api';
import { renderMarkdown } from '../../shared/markdown';
import { KnowledgeCheckDialogComponent } from './knowledge-check-dialog.component';

@Component({
  selector: 'app-learn',
  standalone: true,
  imports: [
    RouterLink,
    MatButtonModule,
    MatExpansionModule,
    MatIconModule,
    MatProgressSpinnerModule,
  ],
  templateUrl: './learn.component.html',
  styleUrl: './learn.component.scss',
})
export class LearnComponent implements OnInit {
  private readonly api = inject(ApiClient);
  private readonly route = inject(ActivatedRoute);
  private readonly snackBar = inject(MatSnackBar);
  private readonly dialog = inject(MatDialog);

  readonly skillKey = signal('');
  readonly data = signal<LearnData | null>(null);
  readonly loading = signal(true);
  readonly loadError = signal('');
  readonly generating = signal(false);
  readonly generateError = signal('');

  readonly totalMinutes = computed(() =>
    (this.data()?.lessons ?? []).reduce((sum, l) => sum + l.estMinutes, 0),
  );

  private readonly htmlCache = new Map<number, string>();

  ngOnInit(): void {
    this.skillKey.set(this.route.snapshot.paramMap.get('skillKey') ?? '');
    void this.load();
  }

  async load(): Promise<void> {
    this.loading.set(true);
    this.loadError.set('');
    try {
      const d = await this.api.getLearn(this.skillKey());
      this.data.set(d);
      // Another tab may be generating; show that state instead of a button.
      this.generating.set(d.lessonSet?.status === 'generating');
    } catch (e: unknown) {
      this.loadError.set((e as Error).message || 'Could not load this step');
    } finally {
      this.loading.set(false);
    }
  }

  async generate(replace = false): Promise<void> {
    if (this.generating()) {
      return;
    }
    this.generating.set(true);
    this.generateError.set('');
    try {
      const d = await this.api.generateLessons(this.skillKey(), replace);
      this.htmlCache.clear();
      this.data.set(d);
      this.snackBar.open(`${d.lessons.length} lessons ready`, 'OK', { duration: 3000 });
    } catch (e: unknown) {
      const err = e as Error & { httpStatus?: number };
      this.generateError.set(err.message || 'Lesson generation failed');
      if (err.httpStatus === 409) {
        void this.load();
      }
    } finally {
      this.generating.set(false);
    }
  }

  checkKnowledge(lesson: Lesson): void {
    this.dialog.open(KnowledgeCheckDialogComponent, {
      data: { lesson },
      maxWidth: '95vw',
      autoFocus: false,
    });
  }

  lessonHtml(lesson: Lesson): string {
    let html = this.htmlCache.get(lesson.id);
    if (html === undefined) {
      html = renderMarkdown(lesson.bodyMarkdown);
      this.htmlCache.set(lesson.id, html);
    }
    return html;
  }
}
