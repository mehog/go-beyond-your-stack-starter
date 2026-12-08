import {
  Component,
  ElementRef,
  HostListener,
  OnInit,
  ViewChild,
  inject,
  signal,
} from '@angular/core';
import { DomSanitizer, SafeHtml } from '@angular/platform-browser';
import { DatePipe } from '@angular/common';
import { MAT_DIALOG_DATA, MatDialogModule } from '@angular/material/dialog';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { ApiClient } from '../../core/api-client.service';
import { KnowledgeCheck, KnowledgeCheckSummary, Lesson } from '../../models/api';

export interface KnowledgeCheckDialogData {
  lesson: Lesson;
}

type Kind = 'quiz' | 'flashcards';

@Component({
  selector: 'app-knowledge-check-dialog',
  standalone: true,
  imports: [DatePipe, MatDialogModule, MatButtonModule, MatIconModule, MatProgressSpinnerModule],
  templateUrl: './knowledge-check-dialog.component.html',
  styleUrl: './knowledge-check-dialog.component.scss',
})
export class KnowledgeCheckDialogComponent implements OnInit {
  readonly data = inject<KnowledgeCheckDialogData>(MAT_DIALOG_DATA);
  private readonly api = inject(ApiClient);
  private readonly sanitizer = inject(DomSanitizer);

  @ViewChild('frame') private frame?: ElementRef<HTMLIFrameElement>;

  readonly checks = signal<KnowledgeCheckSummary[]>([]);
  readonly loadingList = signal(true);
  readonly generating = signal<Kind | null>(null);
  readonly opening = signal(false);
  readonly error = signal('');
  readonly active = signal<KnowledgeCheck | null>(null);
  readonly activeHtml = signal<SafeHtml | null>(null);
  readonly lastResult = signal<{ score: number; total: number } | null>(null);

  ngOnInit(): void {
    void this.loadList();
  }

  async loadList(): Promise<void> {
    this.loadingList.set(true);
    try {
      this.checks.set(await this.api.listChecks(this.data.lesson.id));
    } catch (e: unknown) {
      this.error.set((e as Error).message || 'Could not load checks');
    } finally {
      this.loadingList.set(false);
    }
  }

  async generate(kind: Kind): Promise<void> {
    if (this.generating()) {
      return;
    }
    this.generating.set(kind);
    this.error.set('');
    try {
      const check = await this.api.createCheck(this.data.lesson.id, kind);
      this.show(check);
      void this.loadList();
    } catch (e: unknown) {
      this.error.set((e as Error).message || 'Could not generate the check');
    } finally {
      this.generating.set(null);
    }
  }

  async open(summary: KnowledgeCheckSummary): Promise<void> {
    this.opening.set(true);
    this.error.set('');
    try {
      this.show(await this.api.getCheck(summary.id));
    } catch (e: unknown) {
      this.error.set((e as Error).message || 'Could not open the check');
    } finally {
      this.opening.set(false);
    }
  }

  backToList(): void {
    this.active.set(null);
    this.activeHtml.set(null);
    this.lastResult.set(null);
  }

  private show(check: KnowledgeCheck): void {
    this.lastResult.set(null);
    this.active.set(check);
    // The only bypass in the app: AI-generated HTML goes into srcdoc of an iframe
    // sandboxed with allow-scripts only (no allow-same-origin), so it runs in an
    // opaque origin with no access to cookies, the API or this page. The server
    // also validated it and injected a CSP that blocks all network access.
    this.activeHtml.set(this.sanitizer.bypassSecurityTrustHtml(check.html));
  }

  /** Accepts score messages only from the active check's iframe. */
  @HostListener('window:message', ['$event'])
  onMessage(event: MessageEvent): void {
    const check = this.active();
    const win = this.frame?.nativeElement.contentWindow;
    if (!check || !win || event.source !== win) {
      return;
    }
    const msg = event.data as { type?: unknown; score?: unknown; total?: unknown } | null;
    if (!msg || msg.type !== 'gbys-check-result') {
      return;
    }
    const score = Number(msg.score);
    const total = Number(msg.total);
    if (!Number.isInteger(score) || !Number.isInteger(total) || total < 1 || total > 100 || score < 0 || score > total) {
      return;
    }
    this.lastResult.set({ score, total });
    this.api
      .recordCheckAttempt(check.id, score, total)
      .then((summary) =>
        this.checks.update((list) => list.map((c) => (c.id === summary.id ? summary : c))),
      )
      .catch(() => this.error.set('Your score could not be saved.'));
  }

  /** SQLite datetime('now') is UTC without a zone: "YYYY-MM-DD HH:MM:SS". */
  utc(sqlTime: string): string {
    return sqlTime.replace(' ', 'T') + 'Z';
  }

  kindLabel(kind: Kind): string {
    return kind === 'quiz' ? 'Quiz' : 'Flashcards';
  }
}
