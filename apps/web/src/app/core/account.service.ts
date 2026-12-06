import { Injectable, computed, signal } from '@angular/core';

const STORAGE_KEY = 'gbys.account';

export interface LocalAccount {
  email: string;
  profileId: number;
}

@Injectable({ providedIn: 'root' })
export class AccountService {
  private readonly stored = signal<LocalAccount | null>(this.read());

  readonly account = computed(() => this.stored());

  profileId(): number | null {
    const id = this.stored()?.profileId;
    return id && id > 0 ? id : null;
  }

  isLoggedIn(): boolean {
    return this.profileId() !== null && !!this.stored()?.email;
  }

  save(account: LocalAccount): void {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(account));
    this.stored.set(account);
  }

  clear(): void {
    localStorage.removeItem(STORAGE_KEY);
    this.stored.set(null);
  }

  private read(): LocalAccount | null {
    if (typeof localStorage === 'undefined') {
      return null;
    }
    try {
      const raw = localStorage.getItem(STORAGE_KEY);
      if (!raw) {
        return null;
      }
      const parsed = JSON.parse(raw) as LocalAccount;
      if (!parsed?.email || !parsed.profileId || parsed.profileId <= 0) {
        return null;
      }
      return parsed;
    } catch {
      return null;
    }
  }
}