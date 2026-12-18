import { request } from './client';
import type {
  CreateUserRequest,
  UpdateUserRequest,
  UserResponse,
} from '../types';

export async function createUser(body: CreateUserRequest): Promise<{ id: number }> {
  return request<{ id: number }>('/user', {
    method: 'POST',
    body,
  });
}

export async function getUser(id: number): Promise<UserResponse> {
  return request<UserResponse>(`/user/${id}`, { method: 'GET' });
}

export async function updateUser(body: UpdateUserRequest): Promise<void> {
  await request<void>('/user/me', {
    method: 'PUT',
    body,
  });
}

export function changePassword(current: string, next: string) {
  return request<void>('/user/me/password', {
    method: 'PUT',
    body: { current_password: current, new_password: next },
  });
}
