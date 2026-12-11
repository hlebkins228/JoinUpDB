import { apiUrl } from '../api/client';

export function imageUrl(id: number | null | undefined): string | null {
  if (id == null) return null;
  return apiUrl(`/image/${id}`);
}
