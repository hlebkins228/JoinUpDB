import { request } from './client';
import type { ImageResponse } from '../types';

export async function uploadImage(file: File): Promise<ImageResponse> {
  const form = new FormData();
  form.append('image', file, file.name);
  return request<ImageResponse>('/image', {
    method: 'POST',
    body: form,
  });
}
