import { HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { SessionService } from './session.service';

export const csrfInterceptor: HttpInterceptorFn = (req, next) => {
  const token = inject(SessionService).csrfToken();
  if (token && req.method !== 'GET' && req.method !== 'HEAD') {
    req = req.clone({ setHeaders: { 'X-CSRF-Token': token } });
  }
  return next(req);
};