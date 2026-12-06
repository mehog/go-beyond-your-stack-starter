import { HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { AccountService } from './account.service';
import { SessionService } from './session.service';

const PROFILE_HEADER = 'X-Profile-Id';

export const csrfInterceptor: HttpInterceptorFn = (req, next) => {
  const session = inject(SessionService);
  const account = inject(AccountService);
  const headers: Record<string, string> = {};

  const token = session.csrfToken();
  if (token && req.method !== 'GET' && req.method !== 'HEAD') {
    headers['X-CSRF-Token'] = token;
  }

  const url = req.url;
  const needsProfile =
    url.includes('/api') &&
    !url.includes('/auth/') &&
    !url.includes('/session') &&
    !url.endsWith('/meta') &&
    !url.endsWith('/health');

  const profileId = account.profileId();
  if (needsProfile && profileId) {
    headers[PROFILE_HEADER] = String(profileId);
  }

  if (Object.keys(headers).length > 0) {
    req = req.clone({ setHeaders: headers });
  }
  return next(req);
};