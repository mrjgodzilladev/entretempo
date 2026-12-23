export interface Meta {
  name: string;
  tagline: string;
  version: string;
  locale: string;
  locales: string[];
}

export interface HealthCheck {
  ok: boolean;
  detail?: string;
}

export interface HealthReport {
  status: string;
  version: string;
  checks: Record<string, HealthCheck>;
}

export interface Me {
  user_id: number;
  organization_id: number;
  role: string;
  email: string;
  provider_id: number | null;
}

export interface ServiceItem {
  id: number;
  organization_id: number;
  name: string;
  duration_minutes: number;
  buffer_before_minutes: number;
  buffer_after_minutes: number;
  active: boolean;
}

export interface Professional {
  id: number;
  organization_id: number;
  display_name: string;
  timezone: string;
  active: boolean;
}

export interface Slot {
  start: string;
  end: string;
}

export interface Availability {
  timezone: string;
  organization_timezone: string;
  slots: Slot[];
}

export interface Booking {
  id: number;
  organization_id: number;
  provider_id: number;
  service_id: number;
  customer_id: number;
  start_at: string;
  end_at: string;
  status: string;
  version: number;
  provider_timezone: string;
}

export interface CreateBookingResult {
  booking: Booking;
  manage_token?: string;
  replayed: boolean;
}

export interface RescheduleResult {
  booking: Booking;
  manage_token?: string;
  replayed?: boolean;
}

export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
  ) {
    super(message);
  }
}

function csrfToken(): string {
  const match = document.cookie.match(/(?:^|;\s*)ah_csrf=([^;]+)/);
  return match?.[1] ? decodeURIComponent(match[1]) : '';
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  headers.set('Accept', 'application/json');
  if (init.body) {
    headers.set('Content-Type', 'application/json');
  }
  const response = await fetch(path, { ...init, headers, credentials: 'same-origin' });
  if (!response.ok) {
    let message = `HTTP ${response.status}`;
    try {
      const payload = (await response.json()) as { error?: { message?: string } };
      if (payload.error?.message) {
        message = payload.error.message;
      }
    } catch {
      // keep the status message
    }
    throw new ApiError(response.status, message);
  }
  if (response.status === 204) {
    return undefined as T;
  }
  return (await response.json()) as T;
}

export const fetchMeta = (): Promise<Meta> => request<Meta>('/api/v1/meta');
export const fetchReady = (): Promise<HealthReport> => request<HealthReport>('/readyz');

export async function login(email: string, password: string): Promise<void> {
  await request('/api/v1/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  });
}

export async function logout(): Promise<void> {
  await request('/api/v1/auth/logout', {
    method: 'POST',
    headers: { 'X-CSRF-Token': csrfToken() },
  });
}

export const me = (): Promise<Me> => request<Me>('/api/v1/auth/me');

export const services = (org: string): Promise<ServiceItem[]> =>
  request<ServiceItem[]>(`/api/v1/public/${encodeURIComponent(org)}/services`);

export const providers = (org: string, serviceId: number): Promise<Professional[]> =>
  request<Professional[]>(`/api/v1/public/${encodeURIComponent(org)}/providers?service_id=${serviceId}`);

export const availability = (org: string, serviceId: number, providerId: number, date: string): Promise<Availability> =>
  request<Availability>(
    `/api/v1/public/${encodeURIComponent(org)}/availability?service_id=${serviceId}&provider_id=${providerId}&from=${date}&to=${date}`,
  );

export function createBooking(
  org: string,
  input: { serviceId: number; providerId: number; start: string; name: string; email: string },
): Promise<CreateBookingResult> {
  return request<CreateBookingResult>(`/api/v1/public/${encodeURIComponent(org)}/bookings`, {
    method: 'POST',
    headers: { 'Idempotency-Key': crypto.randomUUID() },
    body: JSON.stringify({
      service_id: input.serviceId,
      provider_id: input.providerId,
      start: input.start,
      customer_name: input.name,
      customer_email: input.email,
      notes: '',
    }),
  });
}

export const manage = (org: string, token: string): Promise<Booking> =>
  request<Booking>(`/api/v1/public/${encodeURIComponent(org)}/manage/${encodeURIComponent(token)}`);

export const cancelManaged = (org: string, token: string): Promise<Booking> =>
  request<Booking>(`/api/v1/public/${encodeURIComponent(org)}/manage/${encodeURIComponent(token)}/cancel`, {
    method: 'POST',
  });

export const rescheduleManaged = (org: string, token: string, start: string): Promise<RescheduleResult> =>
  request<RescheduleResult>(`/api/v1/public/${encodeURIComponent(org)}/manage/${encodeURIComponent(token)}/reschedule`, {
    method: 'POST',
    headers: { 'Idempotency-Key': crypto.randomUUID() },
    body: JSON.stringify({ start }),
  });
