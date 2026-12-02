import { request } from './client';
import type {
  CreateEventRequest,
  Category,
  EventResponse,
  EventSearchParams,
  UpdateEventRequest,
} from '../types';

interface EventsListResponse {
  events: EventResponse[];
}

interface CategoriesListResponse {
  categories: Array<{ id: number; name: string }>;
}

function toSlug(value: string, id: number): string {
  return value
    .trim()
    .toLowerCase()
    .replace(/\s+/g, '-')
    .replace(/[^a-zа-яё0-9-]/gi, '') || `category-${id}`;
}

function toCategory(raw: { id: number; name: string }): Category {
  return {
    id: raw.id,
    name: raw.name,
    slug: toSlug(raw.name, raw.id),
    hue: (raw.id * 47) % 360,
  };
}

export async function searchEvents(
  params: EventSearchParams = {},
): Promise<EventResponse[]> {
  const data = await request<EventsListResponse>('/event', {
    method: 'GET',
    searchParams: {
      name: params.name,
      event_from: params.event_from,
      event_to: params.event_to,
      city: params.city,
      category_id: params.category_id,
    },
  });
  return data.events ?? [];
}

export async function getJoinedEvents(): Promise<EventResponse[]> {
  const data = await request<EventsListResponse>('/user/me/participations', {
    method: 'GET',
  });
  return data.events ?? [];
}

export async function getCreatedEvents(): Promise<EventResponse[]> {
  const data = await request<EventsListResponse>('/user/me/event', {
    method: 'GET',
  });
  return data.events ?? [];
}

export async function getCategories(): Promise<Category[]> {
  const data = await request<CategoriesListResponse>('/categories', {
    method: 'GET',
  });
  return (data.categories ?? []).map(toCategory);
}

export async function getEvent(id: number): Promise<EventResponse> {
  return request<EventResponse>(`/event/${id}`, { method: 'GET' });
}

export async function createEvent(body: CreateEventRequest): Promise<{ id: number }> {
  return request<{ id: number }>('/event', {
    method: 'POST',
    body,
  });
}

export async function updateEvent(body: UpdateEventRequest): Promise<void> {
  const { id, ...fields } = body;
  await request<void>(`/event/${id}`, {
    method: 'PUT',
    body: fields,
  });
}

export async function deleteEvent(id: number): Promise<void> {
  await request<void>(`/event/${id}`, { method: 'DELETE' });
}

export async function joinEvent(id: number): Promise<void> {
  await request<void>(`/event/${id}/participants`, { method: 'POST' });
}

export async function leaveEvent(id: number): Promise<void> {
  await request<void>(`/event/${id}/participants`, { method: 'DELETE' });
}

export async function addEventCategories(
  eventId: number,
  categoryIds: number[],
): Promise<void> {
  await request<void>(`/event/${eventId}/categories`, {
    method: 'POST',
    body: { categoryIds },
  });
}
