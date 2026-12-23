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

export interface BookingView extends Booking {
  customer_name: string;
  customer_email: string;
  provider_name: string;
  service_name: string;
}

export interface HistoryEvent {
  id: number;
  action: string;
  actor_kind: string;
  before?: unknown;
  after?: unknown;
  created_at: string;
}

export interface OrganizationSettings {
  timezone: string;
  locale: string;
  min_notice_minutes: number;
  max_advance_days: number;
  slot_increment_minutes: number;
  cancel_window_hours: number;
  reschedule_limit: number;
}

export interface Diagnostics {
  outbox_pending: number;
  outbox_dead: number;
  oldest_pending?: string;
  worker_last_seen?: string;
}

export interface Customer {
  id: number;
  name: string;
  email?: string;
  phone?: string;
}

export interface AvailabilityRule {
  id: number;
  organization_id: number;
  provider_id: number;
  weekday: number;
  start_local: string;
  end_local: string;
  active: boolean;
}

export interface Resource {
  id: number;
  organization_id: number;
  name: string;
  kind: string;
  active: boolean;
}

export interface Occurrence {
  start_local: string;
  start_at: string;
}

export interface RecurrenceExpansion {
  occurrences: Occurrence[];
  truncated: boolean;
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
  const method = (init.method ?? 'GET').toUpperCase();
  if (method !== 'GET' && method !== 'HEAD' && method !== 'OPTIONS') {
    const token = csrfToken();
    if (token && !headers.has('X-CSRF-Token')) {
      headers.set('X-CSRF-Token', token);
    }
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

export interface LoginResult {
  mfa_required?: boolean;
  challenge?: string;
  user_id?: number;
  organization_id?: number;
  role?: string;
}

export interface MFAStatus {
  enabled: boolean;
  recovery_codes_remaining: number;
}

export async function login(email: string, password: string): Promise<LoginResult> {
  return request<LoginResult>('/api/v1/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  });
}

export async function verifyMfa(challenge: string, code: string): Promise<void> {
  await request('/api/v1/auth/mfa/verify', {
    method: 'POST',
    body: JSON.stringify({ challenge, code }),
  });
}

export const mfaStatus = (): Promise<MFAStatus> => request<MFAStatus>('/api/v1/auth/mfa');

export const enrollMfa = (): Promise<{ secret: string; otpauth_url: string }> =>
  request('/api/v1/auth/mfa/enroll', { method: 'POST' });

export const activateMfa = (code: string): Promise<{ recovery_codes: string[] }> =>
  request('/api/v1/auth/mfa/activate', { method: 'POST', body: JSON.stringify({ code }) });

export const disableMfa = (password: string, code: string): Promise<void> =>
  request<void>('/api/v1/auth/mfa/disable', {
    method: 'POST',
    body: JSON.stringify({ password, code }),
  });

export const regenerateRecoveryCodes = (password: string, code: string): Promise<{ recovery_codes: string[] }> =>
  request('/api/v1/auth/mfa/recovery-codes', {
    method: 'POST',
    body: JSON.stringify({ password, code }),
  });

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

export const managedHistory = (org: string, token: string): Promise<HistoryEvent[]> =>
  request<HistoryEvent[]>(`/api/v1/public/${encodeURIComponent(org)}/manage/${encodeURIComponent(token)}/history`);

// --- admin console ---------------------------------------------------------

export interface BookingQuery {
  from: string;
  to: string;
  providerId?: number;
  status?: string;
  limit?: number;
  offset?: number;
}

export function listBookings(q: BookingQuery): Promise<BookingView[]> {
  const params = new URLSearchParams({ from: q.from, to: q.to });
  if (q.providerId) params.set('provider_id', String(q.providerId));
  if (q.status) params.set('status', q.status);
  if (q.limit) params.set('limit', String(q.limit));
  if (q.offset) params.set('offset', String(q.offset));
  return request<BookingView[]>(`/api/v1/admin/bookings?${params}`);
}

export const getBooking = (id: number): Promise<BookingView> =>
  request<BookingView>(`/api/v1/admin/bookings/${id}`);

export const bookingHistory = (id: number): Promise<HistoryEvent[]> =>
  request<HistoryEvent[]>(`/api/v1/admin/bookings/${id}/history`);

export const cancelBooking = (id: number, reason = ''): Promise<Booking> =>
  request<Booking>(`/api/v1/admin/bookings/${id}/cancel`, {
    method: 'POST',
    body: JSON.stringify({ reason }),
  });

export const completeBooking = (id: number, reason = ''): Promise<Booking> =>
  request<Booking>(`/api/v1/admin/bookings/${id}/complete`, {
    method: 'POST',
    body: JSON.stringify({ reason }),
  });

export const noShowBooking = (id: number, reason = ''): Promise<Booking> =>
  request<Booking>(`/api/v1/admin/bookings/${id}/no-show`, {
    method: 'POST',
    body: JSON.stringify({ reason }),
  });

export const rescheduleBooking = (id: number, start: string, reason = ''): Promise<RescheduleResult> =>
  request<RescheduleResult>(`/api/v1/admin/bookings/${id}/reschedule`, {
    method: 'POST',
    headers: { 'Idempotency-Key': crypto.randomUUID() },
    body: JSON.stringify({ start, reason }),
  });

export const createService = (input: {
  name: string;
  duration_minutes: number;
  buffer_before_minutes: number;
  buffer_after_minutes: number;
}): Promise<ServiceItem> =>
  request<ServiceItem>('/api/v1/admin/services', { method: 'POST', body: JSON.stringify(input) });

export const createProfessional = (input: {
  display_name: string;
  timezone: string;
}): Promise<Professional> =>
  request<Professional>('/api/v1/admin/professionals', { method: 'POST', body: JSON.stringify(input) });

export const assignServiceProvider = (serviceId: number, providerId: number): Promise<void> =>
  request<void>('/api/v1/admin/service-providers', {
    method: 'POST',
    body: JSON.stringify({ service_id: serviceId, provider_id: providerId }),
  });

export const listProfessionals = (): Promise<Professional[]> =>
  request<Professional[]>('/api/v1/admin/professionals');

export const listServices = (): Promise<ServiceItem[]> =>
  request<ServiceItem[]>('/api/v1/admin/services');

export const listResources = (): Promise<Resource[]> =>
  request<Resource[]>('/api/v1/admin/resources');

export const createResource = (input: { name: string; kind: string }): Promise<Resource> =>
  request<Resource>('/api/v1/admin/resources', { method: 'POST', body: JSON.stringify(input) });

export const assignServiceResource = (serviceId: number, resourceId: number): Promise<void> =>
  request<void>('/api/v1/admin/service-resources', {
    method: 'POST',
    body: JSON.stringify({ service_id: serviceId, resource_id: resourceId }),
  });

export const previewRecurrence = (input: {
  rrule: string;
  start_local: string;
  timezone: string;
}): Promise<RecurrenceExpansion> =>
  request<RecurrenceExpansion>('/api/v1/admin/recurrence/preview', {
    method: 'POST',
    body: JSON.stringify(input),
  });

export const listRules = (providerId: number): Promise<AvailabilityRule[]> =>
  request<AvailabilityRule[]>(`/api/v1/admin/availability-rules?provider_id=${providerId}`);

export const createRule = (input: {
  provider_id: number;
  weekday: number;
  start_local: string;
  end_local: string;
}): Promise<AvailabilityRule> =>
  request<AvailabilityRule>('/api/v1/admin/availability-rules', {
    method: 'POST',
    body: JSON.stringify(input),
  });

export const createException = (input: {
  provider_id: number;
  date: string;
  kind: 'unavailable' | 'extra';
  start_local?: string;
  end_local?: string;
  reason?: string;
}): Promise<void> =>
  request<void>('/api/v1/admin/availability-exceptions', {
    method: 'POST',
    body: JSON.stringify(input),
  });

export const createBlock = (input: {
  provider_id?: number;
  start: string;
  end: string;
  reason?: string;
}): Promise<unknown> =>
  request<unknown>('/api/v1/admin/blocks', { method: 'POST', body: JSON.stringify(input) });

export const getSettings = (): Promise<OrganizationSettings> =>
  request<OrganizationSettings>('/api/v1/admin/settings');

export const updateSettings = (patch: Partial<OrganizationSettings>): Promise<OrganizationSettings> =>
  request<OrganizationSettings>('/api/v1/admin/settings', {
    method: 'PATCH',
    body: JSON.stringify(patch),
  });

export const getDiagnostics = (): Promise<Diagnostics> =>
  request<Diagnostics>('/api/v1/admin/diagnostics');

export const searchCustomers = (q: string): Promise<Customer[]> =>
  request<Customer[]>(`/api/v1/admin/customers?q=${encodeURIComponent(q)}`);
