import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';
import { AccountService } from './account.service';

export const accountGuard: CanActivateFn = () => {
  const account = inject(AccountService);
  const router = inject(Router);
  if (account.isLoggedIn()) {
    return true;
  }
  if (account.account()?.email && account.profileId() === null) {
    account.clear();
  }
  return router.createUrlTree(['/welcome']);
};

export const guestGuard: CanActivateFn = () => {
  const account = inject(AccountService);
  const router = inject(Router);
  if (!account.isLoggedIn()) {
    return true;
  }
  return router.createUrlTree(['/']);
};