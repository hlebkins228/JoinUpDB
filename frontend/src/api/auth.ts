import { request } from './client';
import type { AuthResponse } from '../types';

export async function login(loginValue: string, password: string): Promise<AuthResponse | Challenge> {
  return request<AuthResponse | Challenge>('/token', {
    method: 'POST',
    body: {
      login: loginValue,
      password,
    },
  });
}

interface Challenge {
  challenge: string;
  token?: never;
}

export function verifyLogin(challenge: string, code: string) {
  return request<AuthResponse>('/token/verify', { method: 'POST', body: { challenge, code } });
}

export function requestTwoFactor(email: string) {
  return request<Challenge>('/user/me/two-factor', { method: 'POST', body: { email } });
}

export function confirmTwoFactor(challenge: string, code: string) {
  return request<void>('/user/me/two-factor', { method: 'POST', body: { challenge, code } });
}
