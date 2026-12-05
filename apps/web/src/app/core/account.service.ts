import { Injectable, computed, signal } from '@angular/core';
import { Profile } from '../models/api';

const STORAGE_KEY = 'gbys.account';

export interface LocalAccount {
  email: string;
  displayName?: string;
  goalType?: string;
  goalText?: string;
  dailyBudgetMinutes?: number;
}

@Injectable({ providedIn: 'root' })
export class AccountService {
  private readonly stored = signal<LocalAccount | null>(this.read());

  readonly account = computed(() => this.stored());

  isLoggedIn(): boolean {
    return !!this.stored()?.email;
  }

  save(account: LocalAccount): void {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(account));
    this.stored.set(account);
  }

  update(partial: Partial<LocalAccount>): void {
    const current = this.read();
    if (!current) {
      return;
    }
    this.save({ ...current, ...partial });
  }

  clear(): void {
    localStorage.removeItem(STORAGE_KEY);
    this.stored.set(null);
  }

  mergeProfile(dashboardProfile: Profile): Profile {
    const a = this.stored();
    if (!a) {
      return dashboardProfile;
    }
    return {
      ...dashboardProfile,
      displayName: a.displayName?.trim() ? a.displayName : dashboardProfile.displayName,
      goalType: a.goalType?.trim() ? a.goalType : dashboardProfile.goalType,
      goalText: a.goalText?.trim() ? a.goalText : dashboardProfile.goalText,
      dailyBudgetMinutes:
        a.dailyBudgetMinutes && a.dailyBudgetMinutes > 0
          ? a.dailyBudgetMinutes
          : dashboardProfile.dailyBudgetMinutes,
    };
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
      if (!parsed?.email) {
        return null;
      }
      return parsed;
    } catch {
      return null;
    }
  }
}